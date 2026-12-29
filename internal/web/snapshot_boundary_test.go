package web

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"webvirtcloud-go/internal/audit"
	"webvirtcloud-go/internal/auth"
	"webvirtcloud-go/internal/command"
	"webvirtcloud-go/internal/config"
	"webvirtcloud-go/internal/id"
	"webvirtcloud-go/internal/secret"
	"webvirtcloud-go/internal/store"
)

func TestSnapshotCheckpointBoundariesStayIsolated(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	db := newIntegrationStore(t)
	keyDir := t.TempDir()
	if err := os.Chmod(keyDir, 0o700); err != nil {
		t.Fatal(err)
	}
	cipher, err := secret.LoadOrCreate(filepath.Join(keyDir, "master.key"))
	if err != nil {
		t.Fatal(err)
	}
	fakeVirsh, err := filepath.Abs("../../testdata/fake-virsh")
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		SessionTTL: time.Hour, CommandTimeout: 30 * time.Second, MaxTimeout: time.Hour,
		MasterKeyFile: "unused", VirshBin: fakeVirsh, QemuImgBin: "qemu-img",
		QemuIOBin: "qemu-io", QemuNbdBin: "qemu-nbd", MaxOutputBytes: 1024 * 1024,
		MaxArgs: 128, MaxStdinBytes: 1024 * 1024, Workers: 1, ConsoleTokenTTL: time.Minute,
		LoginWindow: time.Minute, LoginMaxFailures: 10, LoginGlobalMaxFailures: 50,
		ImageDir: t.TempDir(),
	}
	runner := command.NewRunner(cfg)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	server, err := New(cfg, db, cipher, runner, audit.New(db, log), log)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(server.routes())
	t.Cleanup(ts.Close)

	adminName := "admin_" + strings.ReplaceAll(id.New(""), "-", "")[:8]
	operatorName := "op_" + strings.ReplaceAll(id.New(""), "-", "")[:8]
	viewerName := "view_" + strings.ReplaceAll(id.New(""), "-", "")[:8]
	adminPassword := "admin-snapshot-password"
	operatorPassword := "operator-snapshot-password"
	viewerPassword := "viewer-snapshot-password"
	for _, user := range []struct{ name, password, role string }{
		{adminName, adminPassword, "admin"},
		{operatorName, operatorPassword, "operator"},
		{viewerName, viewerPassword, "viewer"},
	} {
		hash, hashErr := auth.HashPassword(user.password)
		if hashErr != nil {
			t.Fatal(hashErr)
		}
		if err := db.CreateUser(ctx, store.User{ID: id.New("user"), Username: user.name, PasswordHash: hash, Role: user.role}); err != nil {
			t.Fatal(err)
		}
	}
	admin := loginTestUser(t, ts.URL, adminName, adminPassword)
	csrf := admin.csrf("/")
	hostName := id.New("host")
	status, _, final := admin.request(http.MethodPost, "/hosts/new", url.Values{
		"_csrf": {csrf}, "name": {hostName}, "uri": {"qemu:///system"}, "enabled": {"1"},
	})
	if status != http.StatusOK {
		t.Fatalf("create host status=%d final=%s", status, final)
	}
	hosts, err := db.ListHosts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var host store.Host
	for _, item := range hosts {
		if item.Name == hostName {
			host = item
		}
	}
	if host.ID == "" {
		t.Fatal("isolated host was not created")
	}
	operatorUser := updatedViewer(t, db, operatorName)
	if err := db.GrantHostAccess(ctx, operatorUser.ID, host.ID); err != nil {
		t.Fatal(err)
	}
	operator := loginTestUser(t, ts.URL, operatorName, operatorPassword)
	operatorCSRF := operator.csrf("/")
	vmAction := "/hosts/" + host.ID + "/vms/web-prod/action"
	beforeSnapshot := jobCount(t, db, ctx)
	var body string
	status, _, final = operator.request(http.MethodPost, vmAction, url.Values{
		"_csrf": {operatorCSRF}, "action": {"snapshot-create"}, "snapshot": {"../clean"}, "snapshot_kind": {"internal"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(final, "msg=") || jobCount(t, db, ctx) != beforeSnapshot {
		t.Fatalf("bad snapshot name status=%d final=%s jobs=%d", status, final, jobCount(t, db, ctx))
	}
	status, _, final = operator.request(http.MethodPost, vmAction, url.Values{
		"_csrf": {operatorCSRF}, "action": {"snapshot-delete"}, "snapshot": {"clean"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(final, "msg=") || jobCount(t, db, ctx) != beforeSnapshot {
		t.Fatalf("unconfirmed snapshot delete status=%d final=%s", status, final)
	}
	status, body, final = operator.request(http.MethodPost, vmAction, url.Values{
		"_csrf": {operatorCSRF}, "action": {"snapshot-delete"}, "snapshot": {"clean"}, "confirm": {"yes"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(body, "先删除子快照") || jobCount(t, db, ctx) != beforeSnapshot {
		t.Fatalf("parent snapshot delete status=%d final=%s body=%s", status, final, body)
	}

	beforeLeaf := jobCount(t, db, ctx)
	status, body, final = operator.request(http.MethodPost, vmAction, url.Values{
		"_csrf": {operatorCSRF}, "action": {"snapshot-delete"}, "snapshot": {"child"}, "confirm": {"yes"},
	})
	if status != http.StatusOK || !strings.HasPrefix(final, "/jobs/") || jobCount(t, db, ctx) != beforeLeaf+1 {
		t.Fatalf("leaf snapshot delete status=%d final=%s body=%s jobs=%d", status, final, body, jobCount(t, db, ctx))
	}
	beforeDuplicate := jobCount(t, db, ctx)
	status, body, final = operator.request(http.MethodPost, vmAction, url.Values{
		"_csrf": {operatorCSRF}, "action": {"snapshot-create"}, "snapshot": {"clean"}, "snapshot_kind": {"internal"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(body, "同名快照已经存在") || jobCount(t, db, ctx) != beforeDuplicate {
		t.Fatalf("duplicate snapshot status=%d final=%s body=%s", status, final, body)
	}
	beforeExternal := jobCount(t, db, ctx)
	status, body, final = operator.request(http.MethodPost, vmAction, url.Values{
		"_csrf": {operatorCSRF}, "action": {"snapshot-create"}, "snapshot": {"offline"}, "snapshot_kind": {"external"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(body, "请先关闭虚拟机") || jobCount(t, db, ctx) != beforeExternal {
		t.Fatalf("running external snapshot status=%d final=%s body=%s", status, final, body)
	}
	beforeLive := jobCount(t, db, ctx)
	status, body, final = operator.request(http.MethodPost, vmAction, url.Values{
		"_csrf": {operatorCSRF}, "action": {"snapshot-create"}, "snapshot": {"live"}, "snapshot_kind": {"internal"},
	})
	if status != http.StatusOK || !strings.HasPrefix(final, "/jobs/") || jobCount(t, db, ctx) != beforeLive+1 {
		t.Fatalf("running internal snapshot status=%d final=%s body=%s jobs=%d", status, final, body, jobCount(t, db, ctx))
	}
	offMarker := filepath.Join(os.TempDir(), "wvc-fake-virsh-"+host.ID+"-web-prod")
	if err := os.WriteFile(offMarker, []byte("shut off\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	beforeInactiveCheckpoint := jobCount(t, db, ctx)
	status, body, final = operator.request(http.MethodPost, vmAction, url.Values{
		"_csrf": {operatorCSRF}, "action": {"backup-create"}, "snapshot": {"fresh"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(body, "不能在关机状态") || jobCount(t, db, ctx) != beforeInactiveCheckpoint {
		t.Fatalf("inactive checkpoint create status=%d final=%s body=%s jobs=%d", status, final, body, jobCount(t, db, ctx))
	}
	status, body, final = operator.request(http.MethodPost, vmAction, url.Values{
		"_csrf": {operatorCSRF}, "action": {"backup-delete"}, "snapshot": {"hourly"}, "confirm": {"yes"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(body, "不能在关机状态") || jobCount(t, db, ctx) != beforeInactiveCheckpoint {
		t.Fatalf("inactive checkpoint delete status=%d final=%s body=%s jobs=%d", status, final, body, jobCount(t, db, ctx))
	}
	if err := os.Remove(offMarker); err != nil {
		t.Fatal(err)
	}
	beforeCheckpointDuplicate := jobCount(t, db, ctx)
	status, body, final = operator.request(http.MethodPost, vmAction, url.Values{
		"_csrf": {operatorCSRF}, "action": {"backup-create"}, "snapshot": {"hourly"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(body, "同名检查点已经存在") || jobCount(t, db, ctx) != beforeCheckpointDuplicate {
		t.Fatalf("duplicate checkpoint status=%d final=%s body=%s jobs=%d", status, final, body, jobCount(t, db, ctx))
	}
	beforeParentCheckpoint := jobCount(t, db, ctx)
	status, body, final = operator.request(http.MethodPost, vmAction, url.Values{
		"_csrf": {operatorCSRF}, "action": {"backup-delete"}, "snapshot": {"nightly"}, "confirm": {"yes"},
	})
	if status != http.StatusOK || !strings.HasPrefix(final, "/jobs/") || jobCount(t, db, ctx) != beforeParentCheckpoint+1 {
		t.Fatalf("parent checkpoint delete status=%d final=%s body=%s jobs=%d", status, final, body, jobCount(t, db, ctx))
	}
	beforeLeafCheckpoint := jobCount(t, db, ctx)
	status, body, final = operator.request(http.MethodPost, vmAction, url.Values{
		"_csrf": {operatorCSRF}, "action": {"backup-delete"}, "snapshot": {"hourly"}, "confirm": {"yes"},
	})
	if status != http.StatusOK || !strings.HasPrefix(final, "/jobs/") || jobCount(t, db, ctx) != beforeLeafCheckpoint+1 {
		t.Fatalf("leaf checkpoint delete status=%d final=%s body=%s jobs=%d", status, final, body, jobCount(t, db, ctx))
	}
	beforeFresh := jobCount(t, db, ctx)
	status, body, final = operator.request(http.MethodPost, vmAction, url.Values{
		"_csrf": {operatorCSRF}, "action": {"backup-create"}, "snapshot": {"fresh"},
	})
	if status != http.StatusOK || !strings.HasPrefix(final, "/jobs/") || jobCount(t, db, ctx) != beforeFresh+1 {
		t.Fatalf("checkpoint create status=%d final=%s body=%s jobs=%d", status, final, body, jobCount(t, db, ctx))
	}
	beforeBitmap := jobCount(t, db, ctx)
	status, body, final = operator.request(http.MethodPost, vmAction, url.Values{
		"_csrf": {operatorCSRF}, "action": {"snapshot-revert"}, "snapshot": {"child"}, "confirm": {"yes"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(body, "增量检查点") || !strings.Contains(body, "没有被修改") || jobCount(t, db, ctx) != beforeBitmap {
		t.Fatalf("checkpoint bitmap revert status=%d final=%s body=%s jobs=%d", status, final, body, jobCount(t, db, ctx))
	}
	beforeMissing := jobCount(t, db, ctx)
	status, body, final = operator.request(http.MethodPost, vmAction, url.Values{
		"_csrf": {operatorCSRF}, "action": {"snapshot-revert"}, "snapshot": {"missing-point"}, "confirm": {"yes"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(body, "快照不存在") || jobCount(t, db, ctx) != beforeMissing {
		t.Fatalf("missing snapshot revert status=%d final=%s body=%s jobs=%d", status, final, body, jobCount(t, db, ctx))
	}
	beforeRevert := jobCount(t, db, ctx)
	status, body, final = operator.request(http.MethodPost, vmAction, url.Values{
		"_csrf": {operatorCSRF}, "action": {"snapshot-revert"}, "snapshot": {"clean"}, "confirm": {"yes"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(body, "请先关闭虚拟机") || jobCount(t, db, ctx) != beforeRevert {
		t.Fatalf("external revert while running status=%d final=%s body=%s", status, final, body)
	}
	if err := os.WriteFile(offMarker, []byte("shut off\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	beforeParentRevert := jobCount(t, db, ctx)
	status, body, final = operator.request(http.MethodPost, vmAction, url.Values{
		"_csrf": {operatorCSRF}, "action": {"snapshot-revert"}, "snapshot": {"clean"}, "confirm": {"yes"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(body, "子快照") || !strings.Contains(body, "没有被修改") || jobCount(t, db, ctx) != beforeParentRevert {
		t.Fatalf("external parent revert status=%d final=%s body=%s jobs=%d", status, final, body, jobCount(t, db, ctx))
	}
	if err := os.Remove(offMarker); err != nil {
		t.Fatal(err)
	}
	beforeRestore := jobCount(t, db, ctx)
	status, body, final = operator.request(http.MethodPost, vmAction, url.Values{
		"_csrf": {operatorCSRF}, "action": {"backup-restore"}, "snapshot": {"nightly"}, "confirm": {"yes"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(body, "不能直接恢复整机") || jobCount(t, db, ctx) != beforeRestore {
		t.Fatalf("checkpoint restore status=%d final=%s body=%s", status, final, body)
	}

	viewer := loginTestUser(t, ts.URL, viewerName, viewerPassword)
	viewerCSRF := viewer.csrf("/")
	before := jobCount(t, db, ctx)
	status, body, _ = viewer.request(http.MethodPost, vmAction, url.Values{
		"_csrf": {viewerCSRF}, "action": {"snapshot-delete"}, "snapshot": {"clean"},
	})
	if status != http.StatusForbidden {
		t.Fatalf("viewer snapshot delete status=%d body=%s", status, body)
	}
	status, body, _ = viewer.request(http.MethodPost, vmAction, url.Values{
		"_csrf": {viewerCSRF}, "action": {"snapshot-create"}, "snapshot": {"viewer"},
	})
	if status != http.StatusForbidden {
		t.Fatalf("viewer snapshot create status=%d body=%s", status, body)
	}
	status, body, _ = viewer.request(http.MethodPost, vmAction, url.Values{
		"_csrf": {viewerCSRF}, "action": {"backup-delete"}, "snapshot": {"hourly"}, "confirm": {"yes"},
	})
	if status != http.StatusForbidden {
		t.Fatalf("viewer checkpoint delete status=%d body=%s", status, body)
	}
	if jobs := jobCount(t, db, ctx); jobs != before {
		t.Fatalf("rejected snapshot boundaries queued jobs: before=%d after=%d", before, jobs)
	}
}
