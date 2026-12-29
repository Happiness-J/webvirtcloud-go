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

func TestStoragePageAcceptsEmptyDirectorySource(t *testing.T) {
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
		SessionTTL: time.Hour, CommandTimeout: 30 * time.Second, MaxTimeout: time.Minute,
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
	password := "storage-page-pass"
	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.CreateUser(ctx, store.User{ID: id.New("user"), Username: adminName, PasswordHash: hash, Role: "admin"}); err != nil {
		t.Fatal(err)
	}
	admin := loginTestUser(t, ts.URL, adminName, password)
	hostName := "pool-" + strings.ReplaceAll(id.New(""), "-", "")[:8]
	status, _, final := admin.request(http.MethodPost, "/hosts/new", url.Values{
		"_csrf": {admin.csrf("/hosts/new")}, "name": {hostName}, "uri": {"qemu:///system"}, "enabled": {"1"},
	})
	if status != http.StatusOK || !strings.Contains(final, "/hosts/") {
		t.Fatalf("create isolated host status=%d final=%s", status, final)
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
		t.Fatal("isolated host was not stored")
	}
	page := "/hosts/" + host.ID + "/storage"
	status, body, _ := admin.request(http.MethodGet, page, nil)
	if status != http.StatusOK || !strings.Contains(body, `value="pool-define"`) {
		t.Fatalf("storage page status=%d define=%v", status, strings.Contains(body, `value="pool-define"`))
	}
	sourceField := strings.Index(body, `name="source"`)
	if sourceField < 0 || strings.Contains(body[max(0, sourceField-80):sourceField], "required") {
		t.Fatal("directory pool source is still required before a type is chosen")
	}
	status, _, final = admin.request(http.MethodPost, page+"/action", url.Values{
		"_csrf": {admin.csrf(page)}, "action": {"pool-define"}, "name": {"images"},
		"pool_type": {"dir"}, "target": {"/var/lib/libvirt/images"},
	})
	if status != http.StatusOK || !strings.HasPrefix(final, "/jobs/") {
		t.Fatalf("empty directory source status=%d final=%s", status, final)
	}
	jobs, err := db.ListJobsByHost(ctx, "", true, host.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 1 || jobs[0].Label != "定义存储池 images" {
		t.Fatalf("jobs=%+v", jobs)
	}
}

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
	status, _, _ = operator.request(http.MethodPost, "/hosts/"+host.ID+"/test", url.Values{"_csrf": {operatorCSRF}})
	if status != http.StatusForbidden || jobCount(t, db, ctx) != 0 {
		t.Fatalf("ungranted host test status=%d jobs=%d", status, jobCount(t, db, ctx))
	}
	status, _, _ = operator.request(http.MethodPost, "/hosts/"+host.ID+"/health", url.Values{"_csrf": {operatorCSRF}, "hypervisor": {"qemu"}})
	if status != http.StatusForbidden || jobCount(t, db, ctx) != 0 {
		t.Fatalf("ungranted host health status=%d jobs=%d", status, jobCount(t, db, ctx))
	}
	status, _, _ = operator.request(http.MethodPost, "/users/new", url.Values{
		"_csrf": {operatorCSRF}, "username": {"should-not-exist"}, "password": {"operator-boundary-password"}, "role": {"viewer"},
	})
	if status != http.StatusForbidden {
		t.Fatalf("operator create user status=%d, want 403", status)
	}
	status, _, _ = operator.request(http.MethodPost, "/platform/export", url.Values{"_csrf": {operatorCSRF}})
	if status != http.StatusForbidden {
		t.Fatalf("operator platform export status=%d, want 403", status)
	}
	status, _, _ = operator.request(http.MethodPost, "/hosts/"+host.ID+"/delete", url.Values{"_csrf": {operatorCSRF}, "confirm": {"yes"}, "ack": {"yes"}})
	if status != http.StatusForbidden {
		t.Fatalf("operator host delete status=%d, want 403", status)
	}
	status, _, _ = operator.request(http.MethodPost, "/hosts/"+host.ID+"/vms/web-prod/resource", url.Values{
		"_csrf": {operatorCSRF}, "kind": {"cpu"}, "scope": {"config"}, "cpu_count": {"2"},
	})
	if status != http.StatusForbidden || jobCount(t, db, ctx) != 0 {
		t.Fatalf("ungranted resource status=%d jobs=%d", status, jobCount(t, db, ctx))
	}
	status, _, _ = operator.request(http.MethodPost, "/hosts/"+host.ID+"/vms/web-prod/protection", url.Values{"_csrf": {operatorCSRF}, "enabled": {"1"}})
	if status != http.StatusForbidden {
		t.Fatalf("ungranted protection status=%d, want 403", status)
	}
	status, body, _ = operator.request(http.MethodGet, "/hosts/"+host.ID+"/vms/web-prod/manifest", nil)
	if status != http.StatusForbidden || strings.Contains(body, "web-prod") {
		t.Fatalf("ungranted manifest status=%d body=%s", status, body)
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
	beforeDuplicate := jobCount(t, db, ctx)
	status, _, final = operator.request(http.MethodPost, storage, url.Values{
		"_csrf": {operatorCSRF}, "action": {"volume-create"}, "pool": {"default"},
		"name": {"web.qcow2"}, "capacity": {"1G"}, "format": {"qcow2"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(final, "msg=") || jobCount(t, db, ctx) != beforeDuplicate {
		t.Fatalf("duplicate volume create status=%d final=%s jobs=%d", status, final, jobCount(t, db, ctx))
	}
	beforeOver := jobCount(t, db, ctx)
	status, _, final = operator.request(http.MethodPost, storage, url.Values{
		"_csrf": {operatorCSRF}, "action": {"volume-create"}, "pool": {"default"},
		"name": {"too-big"}, "capacity": {"81G"}, "format": {"qcow2"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(final, "msg=") || jobCount(t, db, ctx) != beforeOver {
		t.Fatalf("oversize volume create status=%d final=%s jobs=%d", status, final, jobCount(t, db, ctx))
	}
	beforeClone := jobCount(t, db, ctx)
	status, _, final = operator.request(http.MethodPost, storage, url.Values{
		"_csrf": {operatorCSRF}, "action": {"volume-clone"}, "pool": {"default"},
		"volume": {"web.qcow2"}, "name": {"web.qcow2"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(final, "msg=") || jobCount(t, db, ctx) != beforeClone {
		t.Fatalf("duplicate volume clone status=%d final=%s jobs=%d", status, final, jobCount(t, db, ctx))
	}
	status, _, final = operator.request(http.MethodPost, storage, url.Values{
		"_csrf": {operatorCSRF}, "action": {"volume-create"}, "pool": {"default"},
		"name": {"data"}, "capacity": {"1G"}, "format": {"qcow2"},
	})
	if status != http.StatusOK || strings.Contains(final, "卷名称无效") || strings.Contains(final, "卷容量格式无效") || strings.Contains(final, "卷名称已存在") || strings.Contains(final, "卷容量超过") {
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

func TestStoragePageListsVolumeFormatFromXML(t *testing.T) {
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
	virsh := filepath.Join(t.TempDir(), "virsh.sh")
	script := `#!/bin/sh
cmd=""
skip=""
for arg in "$@"; do
  if [ -n "$skip" ]; then
    skip=""
    continue
  fi
  case "$arg" in
    --connect) skip=1 ;;
    --*) ;;
    *) cmd="$arg"; break ;;
  esac
done
case "$cmd" in
  pool-list)
    case " $* " in
      *" --name "*) printf 'flow\n' ;;
      *) printf ' Name   State    Autostart   Persistent\n------------------------------------------\n flow   active   no          yes\n' ;;
    esac
    ;;
  pool-info)
    printf 'Name:           flow\nState:          running\nCapacity:       1.00 GiB\nAllocation:     1.00 MiB\nAvailable:      1023.00 MiB\n'
    ;;
  vol-list)
    printf ' Name        Path\n-----------------------------------------------\n disk.qcow2  /var/tmp/wvc-flow/disk.qcow2\n'
    ;;
  vol-info)
    printf 'Name:           disk.qcow2\nType:           file\nCapacity:       8.00 MiB\nAllocation:     196.00 KiB\n'
    ;;
  vol-dumpxml)
    printf '<volume><name>disk.qcow2</name><capacity unit="bytes">8388608</capacity><target><format type="raw"/></target></volume>\n'
    ;;
  list|domblklist|snapshot-list)
    printf '\n'
    ;;
  *)
    printf 'unexpected %s\n' "$cmd" >&2
    exit 1
    ;;
esac
`
	if err := os.WriteFile(virsh, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		SessionTTL: time.Hour, CommandTimeout: 30 * time.Second, MaxTimeout: time.Minute,
		MasterKeyFile: "unused", VirshBin: virsh, QemuImgBin: "wvc-missing-qemu-img",
		QemuIOBin: "wvc-missing-qemu-io", QemuNbdBin: "wvc-missing-qemu-nbd", MaxOutputBytes: 1024 * 1024,
		MaxArgs: 128, MaxStdinBytes: 1024 * 1024, Workers: 1, ConsoleTokenTTL: time.Minute,
		LoginWindow: time.Minute, LoginMaxFailures: 10, LoginGlobalMaxFailures: 50,
		ImageDir: t.TempDir(),
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	server, err := New(cfg, db, cipher, command.NewRunner(cfg), audit.New(db, log), log)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(server.routes())
	t.Cleanup(ts.Close)
	adminName := "fmt_" + strings.ReplaceAll(id.New(""), "-", "")[:8]
	password := "storage-format-pass"
	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.CreateUser(ctx, store.User{ID: id.New("user"), Username: adminName, PasswordHash: hash, Role: "admin"}); err != nil {
		t.Fatal(err)
	}
	admin := loginTestUser(t, ts.URL, adminName, password)
	hostName := "fmt-" + strings.ReplaceAll(id.New(""), "-", "")[:8]
	status, _, final := admin.request(http.MethodPost, "/hosts/new", url.Values{
		"_csrf": {admin.csrf("/hosts/new")}, "name": {hostName}, "uri": {"qemu:///system"}, "enabled": {"1"},
	})
	if status != http.StatusOK || !strings.Contains(final, "/hosts/") {
		t.Fatalf("create isolated host status=%d final=%s", status, final)
	}
	hosts, err := db.ListHosts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var hostID string
	for _, item := range hosts {
		if item.Name == hostName {
			hostID = item.ID
		}
	}
	if hostID == "" {
		t.Fatal("isolated host was not stored")
	}
	status, body, _ := admin.request(http.MethodGet, "/hosts/"+hostID+"/storage?pool=flow", nil)
	if status != http.StatusOK {
		t.Fatalf("storage page status=%d", status)
	}
	if !strings.Contains(body, "8.0 MiB") || !strings.Contains(body, "原始磁盘容器") {
		t.Fatalf("size or raw format missing from storage page")
	}
	if strings.Contains(body, "QCOW2 容器") {
		t.Fatal("raw volume named .qcow2 was listed as QCOW2")
	}
}
