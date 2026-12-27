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

func TestStorageSnapshotBackupBoundariesStayIsolated(t *testing.T) {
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
	fakeQemuImg, err := filepath.Abs("../../testdata/fake-qemu-img")
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		SessionTTL: time.Hour, CommandTimeout: 30 * time.Second, MaxTimeout: time.Minute,
		MasterKeyFile: "unused", VirshBin: fakeVirsh, QemuImgBin: fakeQemuImg,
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
	adminPassword := "admin-boundary-password"
	operatorPassword := "operator-boundary-password"
	viewerPassword := "viewer-boundary-password"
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
	otherName := hostName + "-other"
	status, _, final = admin.request(http.MethodPost, "/hosts/new", url.Values{
		"_csrf": {csrf}, "name": {otherName}, "uri": {"qemu:///system"}, "enabled": {"1"},
	})
	if status != http.StatusOK {
		t.Fatalf("create other host status=%d final=%s", status, final)
	}

	hosts, err = db.ListHosts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var other store.Host
	for _, item := range hosts {
		if item.Name == otherName {
			other = item
		}
	}
	if other.ID == "" || other.ID == host.ID {
		t.Fatal("second isolated host was not created")
	}
	operatorUser := updatedViewer(t, db, operatorName)
	if err := db.GrantHostAccess(ctx, operatorUser.ID, other.ID); err != nil {
		t.Fatal(err)
	}
	operator := loginTestUser(t, ts.URL, operatorName, operatorPassword)
	operatorCSRF := operator.csrf("/")
	storage := "/hosts/" + host.ID + "/storage/action"
	status, body, _ := operator.request(http.MethodPost, storage, url.Values{
		"_csrf": {operatorCSRF}, "action": {"pool-define"}, "pool_type": {"dir"},
		"name": {"iso-pool"}, "target": {"/var/lib/libvirt/images/iso"}, "source": {"local"},
	})
	if status != http.StatusForbidden || strings.Contains(body, "iso-pool") {
		t.Fatalf("ungranted pool define status=%d body=%s", status, body)
	}
	if jobs := jobCount(t, db, ctx); jobs != 0 {
		t.Fatalf("ungranted pool define queued %d jobs", jobs)
	}
	if err := db.GrantHostAccess(ctx, operatorUser.ID, host.ID); err != nil {
		t.Fatal(err)
	}
	status, body, final = operator.request(http.MethodPost, storage, url.Values{
		"_csrf": {operatorCSRF}, "action": {"pool-define"}, "pool_type": {"dir"},
		"name": {"../escape"}, "target": {"/var/lib/libvirt/images/iso"}, "source": {"local"},
	})
	if status != http.StatusOK || !strings.Contains(body, "存储池参数无效") || strings.HasPrefix(final, "/jobs/") {
		t.Fatalf("bad pool name status=%d final=%s body=%s", status, final, body)
	}
	status, body, final = operator.request(http.MethodPost, storage, url.Values{
		"_csrf": {operatorCSRF}, "action": {"pool-define"}, "pool_type": {"dir"},
		"name": {"iso-pool"}, "target": {"/var/lib/libvirt/images/../secret"}, "source": {"local"},
	})
	if status != http.StatusOK || !strings.Contains(body, "存储池参数无效") || strings.HasPrefix(final, "/jobs/") {
		t.Fatalf("bad pool path status=%d final=%s body=%s", status, final, body)
	}
	status, _, final = operator.request(http.MethodPost, storage, url.Values{
		"_csrf": {operatorCSRF}, "action": {"pool-define"}, "pool_type": {"dir"},
		"name": {"iso-pool"}, "target": {"/var/lib/libvirt/images/iso"}, "source": {"local"},
	})
	if status != http.StatusOK || !strings.HasPrefix(final, "/jobs/job_") {
		t.Fatalf("pool define status=%d final=%s", status, final)
	}
	if jobs := jobCount(t, db, ctx); jobs != 1 {
		t.Fatalf("pool define queued %d jobs, want 1", jobs)
	}

	beforeVolume := jobCount(t, db, ctx)
	status, _, final = operator.request(http.MethodPost, storage, url.Values{
		"_csrf": {operatorCSRF}, "action": {"volume-create"}, "pool": {"default"},
		"name": {"../disk"}, "capacity": {"1G"}, "format": {"qcow2"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || strings.Contains(final, "pool=") || !strings.Contains(final, "msg=") || jobCount(t, db, ctx) != beforeVolume {
		t.Fatalf("bad volume name status=%d final=%s jobs=%d", status, final, jobCount(t, db, ctx))
	}
	beforeSize := jobCount(t, db, ctx)
	status, _, final = operator.request(http.MethodPost, storage, url.Values{
		"_csrf": {operatorCSRF}, "action": {"volume-create"}, "pool": {"default"},
		"name": {"data"}, "capacity": {"not-a-size"}, "format": {"qcow2"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(final, "msg=") || jobCount(t, db, ctx) != beforeSize {
		t.Fatalf("bad volume size status=%d final=%s jobs=%d", status, final, jobCount(t, db, ctx))
	}
	status, _, final = operator.request(http.MethodPost, storage, url.Values{
		"_csrf": {operatorCSRF}, "action": {"volume-create"}, "pool": {"default"},
		"name": {"data"}, "capacity": {"1G"}, "format": {"qcow2"},
	})
	if status != http.StatusOK || strings.Contains(final, "卷名称无效") || strings.Contains(final, "卷容量格式无效") {
		t.Fatalf("valid volume create was rejected as a name or size error: status=%d final=%s", status, final)
	}

	beforePoolDelete := jobCount(t, db, ctx)
	status, _, final = operator.request(http.MethodPost, storage, url.Values{
		"_csrf": {operatorCSRF}, "action": {"pool-delete"}, "pool": {"default"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(final, "msg=") || jobCount(t, db, ctx) != beforePoolDelete {
		t.Fatalf("unconfirmed pool delete status=%d final=%s", status, final)
	}
	status, _, final = operator.request(http.MethodPost, storage, url.Values{
		"_csrf": {operatorCSRF}, "action": {"pool-delete"}, "pool": {"default"}, "confirm": {"yes"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(final, "msg=") || jobCount(t, db, ctx) != beforePoolDelete {
		t.Fatalf("active pool delete status=%d final=%s", status, final)
	}
	beforeVolumeDelete := jobCount(t, db, ctx)
	status, _, final = operator.request(http.MethodPost, storage, url.Values{
		"_csrf": {operatorCSRF}, "action": {"volume-delete"}, "pool": {"default"}, "volume": {"web.qcow2"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(final, "msg=") || jobCount(t, db, ctx) != beforeVolumeDelete {
		t.Fatalf("unconfirmed volume delete status=%d final=%s", status, final)
	}
	status, _, final = operator.request(http.MethodPost, storage, url.Values{
		"_csrf": {operatorCSRF}, "action": {"volume-delete"}, "pool": {"default"}, "volume": {"web.qcow2"}, "confirm": {"yes"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(final, "msg=") || jobCount(t, db, ctx) != beforeVolumeDelete {
		t.Fatalf("in-use volume delete status=%d final=%s", status, final)
	}

	vmAction := "/hosts/" + host.ID + "/vms/web-prod/action"
	beforeSnapshot := jobCount(t, db, ctx)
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
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(body, "子检查点") || jobCount(t, db, ctx) != beforeParentCheckpoint {
		t.Fatalf("parent checkpoint delete status=%d final=%s body=%s", status, final, body)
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
	status, body, final = operator.request(http.MethodPost, vmAction, url.Values{
		"_csrf": {operatorCSRF}, "action": {"snapshot-revert"}, "snapshot": {"clean"}, "confirm": {"yes"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(body, "请先关闭虚拟机") || jobCount(t, db, ctx) != beforeSnapshot {
		t.Fatalf("external revert while running status=%d final=%s body=%s", status, final, body)
	}
	status, body, final = operator.request(http.MethodPost, vmAction, url.Values{
		"_csrf": {operatorCSRF}, "action": {"backup-restore"}, "snapshot": {"nightly"}, "confirm": {"yes"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(body, "不能直接恢复整机") || jobCount(t, db, ctx) != beforeSnapshot {
		t.Fatalf("checkpoint restore status=%d final=%s body=%s", status, final, body)
	}

	viewer := loginTestUser(t, ts.URL, viewerName, viewerPassword)
	viewerCSRF := viewer.csrf("/")
	status, body, _ = viewer.request(http.MethodPost, storage, url.Values{
		"_csrf": {viewerCSRF}, "action": {"volume-create"}, "pool": {"default"},
		"name": {"viewer-disk"}, "capacity": {"1G"}, "format": {"qcow2"},
	})
	if status != http.StatusForbidden {
		t.Fatalf("viewer volume create status=%d body=%s", status, body)
	}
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
		t.Fatalf("rejected boundaries queued jobs: before=%d after=%d", before, jobs)
	}
}

func jobCount(t *testing.T, db *store.Store, ctx context.Context) int {
	t.Helper()
	jobs, err := db.ListJobs(ctx, "", true, 50)
	if err != nil {
		t.Fatal(err)
	}
	return len(jobs)
}
