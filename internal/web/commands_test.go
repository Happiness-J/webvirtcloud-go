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
	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/secret"

	"webvirtcloud-go/internal/store"
)

func TestJobHostLabel(t *testing.T) {
	tests := []struct {
		name string
		job  store.Job
		want string
	}{
		{name: "existing host", job: store.Job{HostID: "host-1", HostName: "kvm-1", Tool: "virsh"}, want: "kvm-1"},
		{name: "legacy host-bound tool without id", job: store.Job{Tool: "virt-install"}, want: "未绑定主机（不会执行）"},
		{name: "deleted host with stale id", job: store.Job{HostID: "host-1", Tool: "virsh"}, want: "主机已删除或不可用"},
		{name: "legacy unbound job", job: store.Job{Tool: "qemu-img"}, want: "未绑定主机（不会执行）"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := jobHostLabel(tc.job); got != tc.want {
				t.Fatalf("jobHostLabel() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestCommandArgsFromForm(t *testing.T) {
	cases := []struct {
		name  string
		form  url.Values
		want  []string
		error bool
	}{
		{
			name: "builder json", form: url.Values{"mode": {"builder"}, "args_json": {`["start","web-prod","--paused"]`}},
			want: []string{"start", "web-prod", "--paused"},
		},
		{
			name: "advanced raw args", form: url.Values{"mode": {"advanced"}, "raw_args": {`snapshot-list --domain "web prod"`}},
			want: []string{"snapshot-list", "--domain", "web prod"},
		},
		{
			name: "legacy raw args", form: url.Values{"args": {"list --all"}},
			want: []string{"list", "--all"},
		},
		{name: "empty builder for zero-argument tools", form: url.Values{"mode": {"builder"}, "args_json": {`[]`}}, want: []string{}},
		{name: "malformed builder", form: url.Values{"mode": {"builder"}, "args_json": {`{`}}, error: true},
		{name: "empty advanced", form: url.Values{"mode": {"advanced"}, "raw_args": {``}}, error: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/hosts/host/command", strings.NewReader(tc.form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			if err := req.ParseForm(); err != nil {
				t.Fatal(err)
			}
			got, err := commandArgsFromForm(req)
			if tc.error {
				if err == nil {
					t.Fatalf("commandArgsFromForm() = %#v, want error", got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if strings.Join(got, "\x00") != strings.Join(tc.want, "\x00") {
				t.Fatalf("commandArgsFromForm() = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestCloneAndSnapshotNamesAcceptSpaces(t *testing.T) {
	args, err := cloneArgs("web prod", "web copy", false)
	if err != nil || strings.Join(args, " ") != "--original web prod --name web copy --auto-clone" {
		t.Fatalf("clone args = %#v err=%v", args, err)
	}
	args, destructive, err := actionArgs("snapshot-create", "web prod", "before upgrade")
	if err != nil || destructive || strings.Join(args, " ") != "snapshot-create-as web prod before upgrade" {
		t.Fatalf("snapshot args = %#v destructive=%v err=%v", args, destructive, err)
	}
	if strings.Join(snapshotCreateArgs("web prod", "before upgrade", "running", true), " ") != "snapshot-create-as web prod before upgrade --quiesce" {
		t.Fatal("running snapshot with an agent must quiesce")
	}
	if strings.Join(snapshotCreateArgs("web prod", "before upgrade", "running", false), " ") != "snapshot-create-as web prod before upgrade" {
		t.Fatal("running snapshot without an agent must not quiesce")
	}
	args, destructive, err = actionArgs("snapshot-revert", "web prod", "before upgrade")
	if err != nil || !destructive || strings.Join(args, " ") != "snapshot-revert web prod before upgrade" {
		t.Fatalf("snapshot revert = %#v destructive=%v err=%v", args, destructive, err)
	}
	args, destructive, err = actionArgs("snapshot-delete", "web prod", "before upgrade")
	if err != nil || !destructive || strings.Join(args, " ") != "snapshot-delete web prod before upgrade" {
		t.Fatalf("snapshot delete = %#v destructive=%v err=%v", args, destructive, err)
	}
	if _, _, err = actionArgs("snapshot-revert", "web prod", "../other"); err == nil {
		t.Fatal("snapshot revert must reject a name that escapes the operand")
	}
	if _, _, err = actionArgs("snapshot-create-external", "web prod", "base"); err == nil {
		t.Fatal("external snapshot must not be built from the generic action arguments")
	}
	disks := []libvirt.BlockDevice{{Device: "disk", Type: "file", Target: "vda", Source: "/var/lib/libvirt/images/web.qcow2"}, {Device: "cdrom", Type: "file", Target: "sda", Source: "/var/lib/libvirt/images/install.iso"}}
	args, err = externalSnapshotCreateArgs("web prod", "before upgrade", disks, "/var/lib/libvirt/images")
	want := "snapshot-create-as web prod before upgrade --disk-only --atomic --diskspec vda,snapshot=external,file=/var/lib/libvirt/images/before upgrade-vda.qcow2"
	if err != nil || strings.Join(args, " ") != want {
		t.Fatalf("external snapshot = %#v err=%v", args, err)
	}
	if _, err = externalSnapshotCreateArgs("web prod", "../other", disks, "/var/lib/libvirt/images"); err == nil {
		t.Fatal("external snapshot accepted a path-like name")
	}
	if _, err = externalSnapshotCreateArgs("web prod", "base", disks, "relative"); err == nil {
		t.Fatal("external snapshot accepted a relative directory")
	}
	if _, err = externalSnapshotCreateArgs("web prod", "base", nil, "/var/lib/libvirt/images"); err == nil {
		t.Fatal("external snapshot accepted a domain without disks")
	}
}

func TestManagedStartUsesPlainVirshStart(t *testing.T) {
	args, destructive, err := actionArgs("managed-start", "web prod", "")
	if err != nil || destructive || strings.Join(args, " ") != "start web prod" {
		t.Fatalf("managed-start = %#v destructive=%v err=%v", args, destructive, err)
	}
	if _, err := command.JobMinimumRole("vm-action", "virsh", args); err != nil {
		t.Fatalf("plain start rejected: %v", err)
	}
	if _, err := command.JobMinimumRole("vm-action", "virsh", []string{"start", "web prod", "--managed"}); err == nil {
		t.Fatal("virsh start --managed must be rejected")
	}
}

func TestGuestFilesystemFreezeArgs(t *testing.T) {
	args, destructive, err := actionArgs("guest-fsfreeze", "web prod", "")
	if err != nil || !destructive || strings.Join(args, " ") != "domfsfreeze web prod" {
		t.Fatalf("freeze = %#v destructive=%v err=%v", args, destructive, err)
	}
	args, destructive, err = actionArgs("guest-fsthaw", "web prod", "")
	if err != nil || destructive || strings.Join(args, " ") != "domfsthaw web prod" {
		t.Fatalf("thaw = %#v destructive=%v err=%v", args, destructive, err)
	}
}

func TestUndefineArgsRemovesNVRAMWithoutTouchingDisks(t *testing.T) {
	kept := undefineArgs("onyx", false)
	if strings.Join(kept, " ") != "undefine onyx --snapshots-metadata --checkpoints-metadata --nvram" {
		t.Fatalf("kept disks = %#v", kept)
	}
	removed := undefineArgs("onyx", true)
	if strings.Join(removed, " ") != "undefine onyx --snapshots-metadata --checkpoints-metadata --nvram --remove-all-storage" {
		t.Fatalf("removed disks = %#v", removed)
	}
	panel, destructive, err := actionArgs("undefine", "onyx", "")
	if err != nil || !destructive || strings.Join(panel, " ") != strings.Join(kept, " ") {
		t.Fatalf("panel undefine = %#v destructive=%v err=%v", panel, destructive, err)
	}
}

func TestVMTransferArgs(t *testing.T) {
	args, err := exportArgs("web-01", "/var/lib/libvirt/exports")
	if err != nil || strings.Join(args, " ") != "dumpxml --inactive web-01" {
		t.Fatalf("export = %#v err=%v", args, err)
	}
	args, err = importArgs("/var/lib/libvirt/exports", "web-01")
	if err != nil || strings.Join(args, " ") != "define /var/lib/libvirt/exports/web-01.xml" {
		t.Fatalf("import = %#v err=%v", args, err)
	}
}

func TestExternalSnapshotRevertRequiresShutdown(t *testing.T) {
	kind := snapshotKind([]libvirt.Snapshot{{Name: "base", Kind: "external"}, {Name: "inner", Kind: "internal"}}, "base")
	if kind != "external" {
		t.Fatalf("kind = %s", kind)
	}
	if snapshotKind(nil, "missing") != "" {
		t.Fatal("unknown snapshot must not be treated as external")
	}
}

func TestExternalSnapshotFileExists(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/base-vda.qcow2", []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	exists, err := externalSnapshotFileExists(dir, []string{dir + "/base-vda.qcow2"})
	if err != nil || !exists {
		t.Fatalf("exists = %v %v", exists, err)
	}
	exists, err = externalSnapshotFileExists(dir, []string{dir + "/missing-vda.qcow2"})
	if err != nil || exists {
		t.Fatalf("missing = %v %v", exists, err)
	}
	if _, err = externalSnapshotFileExists(dir, []string{dir + "/../escape-vda.qcow2"}); err == nil {
		t.Fatal("path escape was accepted")
	}
}

func TestCloneRejectsSameName(t *testing.T) {
	_, err := cloneArgs("web", "web", false)
	if err == nil || err.Error() != "克隆名称不能与源虚拟机相同" {
		t.Fatalf("same name err = %v", err)
	}
}

func TestCloneDuplicateNameDoesNotQueue(t *testing.T) {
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

	operatorName := "op_" + strings.ReplaceAll(id.New(""), "-", "")[:8]
	hash, err := auth.HashPassword("operator-clone-password")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.CreateUser(ctx, store.User{ID: id.New("user"), Username: operatorName, PasswordHash: hash, Role: "operator"}); err != nil {
		t.Fatal(err)
	}
	adminName := "admin_" + strings.ReplaceAll(id.New(""), "-", "")[:8]
	adminHash, err := auth.HashPassword("admin-clone-password")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.CreateUser(ctx, store.User{ID: id.New("user"), Username: adminName, PasswordHash: adminHash, Role: "admin"}); err != nil {
		t.Fatal(err)
	}
	admin := loginTestUser(t, ts.URL, adminName, "admin-clone-password")
	status, _, final := admin.request(http.MethodPost, "/hosts/new", url.Values{
		"_csrf": {admin.csrf("/")}, "name": {id.New("host")}, "uri": {"qemu:///system"}, "enabled": {"1"},
	})
	if status != http.StatusOK {
		t.Fatalf("create host status=%d final=%s", status, final)
	}
	hosts, err := db.ListHosts(ctx)
	if err != nil || len(hosts) != 1 {
		t.Fatalf("hosts = %+v err=%v", hosts, err)
	}
	operatorUser, err := db.GetUserByUsername(ctx, operatorName)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.GrantHostAccess(ctx, operatorUser.ID, hosts[0].ID); err != nil {
		t.Fatal(err)
	}
	operator := loginTestUser(t, ts.URL, operatorName, "operator-clone-password")
	action := "/hosts/" + hosts[0].ID + "/vms/web-prod/action"
	offMarker := filepath.Join(os.TempDir(), "wvc-fake-virsh-"+hosts[0].ID+"-web-prod")
	if err := os.WriteFile(offMarker, []byte("shut off\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Remove(offMarker) })
	before := jobCount(t, db, ctx)
	status, _, final = operator.request(http.MethodPost, action, url.Values{
		"_csrf": {operator.csrf("/")}, "action": {"clone"}, "snapshot": {"db-staging"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(final, "msg=") || jobCount(t, db, ctx) != before {
		t.Fatalf("duplicate clone status=%d final=%s jobs=%d", status, final, jobCount(t, db, ctx))
	}
	decoded, err := url.QueryUnescape(final)
	if err != nil || !strings.Contains(decoded, "这个名称已经有虚拟机") {
		t.Fatalf("duplicate clone message = %q err=%v", final, err)
	}
}

func TestCloneRejectsLinked(t *testing.T) {
	if _, err := cloneArgs("web", "web-2", true); err == nil || !strings.Contains(err.Error(), "链接克隆不可用") {
		t.Fatalf("linked clone err = %v", err)
	}
	args, err := cloneArgs("web", "web-2", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(args) != 5 || args[4] != "--auto-clone" {
		t.Fatalf("args = %#v", args)
	}
}
