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

func TestVMCreateArgsDoesNotWriteCloudInitSeedBeforeValidation(t *testing.T) {
	dir := t.TempDir()
	server := &Server{cfg: config.Config{ImageDir: dir}}
	_, err := server.vmCreateArgs(context.Background(), "host", "web-01", 1, 1, 1, "", "", "generic", cloudInitSpec{
		Hostname: "web-01",
		Username: "operator",
		Address:  "192.0.2.10/24",
	})
	if err == nil {
		t.Fatal("incomplete static network was accepted")
	}
	entries, readErr := os.ReadDir(filepath.Join(dir, "cloud-init"))
	if readErr == nil && len(entries) != 0 {
		t.Fatalf("rejected cloud-init wrote %d seed files", len(entries))
	}
}

func TestCreateFormShowsISOBasename(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	var rendered strings.Builder
	page := pageData{CSRF: "token", Data: map[string]any{
		"Host":       struct{ ID, Name string }{ID: "host_1", Name: "lab"},
		"OSProfiles": osProfiles(),
		"Sizes":      vmSizes(),
		"ISOs":       []string{"/var/lib/libvirt/images/install.iso"},
	}}
	if err := templates["vm_create"].ExecuteTemplate(&rendered, "content", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	if !strings.Contains(body, `value="/var/lib/libvirt/images/install.iso">install.iso`) {
		t.Fatal("ISO option did not show the file name")
	}
	if strings.Contains(body, `>/var/lib/libvirt/images/install.iso<`) {
		t.Fatal("ISO option showed the full path")
	}
}

func TestCreateGraphicsRejectsUnknownValue(t *testing.T) {
	for _, graphics := range []string{"", "vnc", "spice", "none"} {
		if !knownCreateGraphics(graphics) {
			t.Fatalf("graphics %q should be accepted", graphics)
		}
	}
	if knownCreateGraphics("rdp") {
		t.Fatal("unknown graphics value was accepted")
	}
}

func TestCreateOptionsStayBeforeNetworkAndCloudInit(t *testing.T) {
	args := []string{"--name", "web-01", "--import", "--network", "network=lab", "--cloud-init", "user-data=/cidata.iso,network-config=/cidata.iso"}
	got := insertAfterInstallSource(args, []string{"--boot", "hd,menu=off", "--tpm", "backend.type=emulator,model=tpm-crb,version=2.0"})
	joined := strings.Join(got, " ")
	want := "--import --boot hd,menu=off --tpm backend.type=emulator,model=tpm-crb,version=2.0 --network network=lab --cloud-init"
	if !strings.Contains(joined, want) {
		t.Fatalf("order = %s", joined)
	}
	cdrom := insertAfterInstallSource([]string{"--cdrom", "/images/install.iso", "--network", "network=lab"}, []string{"--boot", "cdrom,hd,menu=off"})
	if strings.Join(cdrom, " ") != "--cdrom /images/install.iso --boot cdrom,hd,menu=off --network network=lab" {
		t.Fatalf("cdrom order = %v", cdrom)
	}
}

func TestVMCreateDuplicateNameQueuesNothing(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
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
		ImageDir: t.TempDir(), MaxOutputBytes: 1024 * 1024, MaxArgs: 128, MaxStdinBytes: 1024 * 1024,
		ConsoleTokenTTL: time.Minute, LoginWindow: time.Minute, LoginMaxFailures: 10, LoginGlobalMaxFailures: 50,
	}
	runner := command.NewRunner(cfg)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	server, err := New(cfg, db, cipher, runner, audit.New(db, log), log)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(server.routes())
	defer ts.Close()

	adminName := "admin_" + strings.ReplaceAll(id.New(""), "-", "")[:8]
	hash, err := auth.HashPassword("admin-test-password")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.CreateUser(ctx, store.User{ID: id.New("user"), Username: adminName, PasswordHash: hash, Role: "admin"}); err != nil {
		t.Fatal(err)
	}
	admin := loginTestUser(t, ts.URL, adminName, "admin-test-password")
	csrf := admin.csrf("/hosts/new")
	status, _, final := admin.request(http.MethodPost, "/hosts/new", url.Values{
		"_csrf": {csrf}, "name": {"lab"}, "uri": {"qemu:///system"}, "enabled": {"1"},
	})
	if status != http.StatusOK || !strings.HasPrefix(final, "/hosts/host_") {
		t.Fatalf("create host status=%d final=%s", status, final)
	}
	hostID := strings.TrimPrefix(strings.Split(final, "?")[0], "/hosts/")
	before := jobCount(t, db, ctx)
	status, body, final := admin.request(http.MethodPost, "/hosts/"+hostID+"/vms/new", url.Values{
		"_csrf": {admin.csrf("/hosts/" + hostID + "/vms/new")}, "name": {"web-prod"},
		"os_profile": {"generic"}, "vcpus": {"1"}, "memory": {"1"}, "disk": {"1"},
		"graphics": {"vnc"}, "video_model": {"virtio"}, "video_vram": {"64"},
		"disk_bus": {"virtio"}, "firmware": {"bios"}, "cpu_mode": {"host-model"},
	})
	if status != http.StatusOK || strings.HasPrefix(final, "/jobs/") || !strings.Contains(body, "这个名称已经有虚拟机") || jobCount(t, db, ctx) != before {
		t.Fatalf("duplicate create status=%d final=%s jobs=%d body=%s", status, final, jobCount(t, db, ctx), body)
	}
	if strings.Contains(body, "virt-install") {
		t.Fatal("duplicate create rendered an install command")
	}
}

func TestCreateWizardStepsExposeStateBesideFields(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	var rendered strings.Builder
	page := pageData{CSRF: "token", Data: map[string]any{
		"Host":       struct{ ID, Name string }{ID: "host_1", Name: "lab"},
		"OSProfiles": osProfiles(),
		"Sizes":      vmSizes(),
	}}
	if err := templates["vm_create"].ExecuteTemplate(&rendered, "content", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{
		`id="vm-create-form" autocomplete="off"`,
		`id="create-steps"`,
		`data-step="os" aria-current="step" tabindex="0" role="button"`,
		`data-step="size" tabindex="0" role="button"`,
		`data-step="name" tabindex="0" role="button"`,
		`id="create-cancel" href="/vms"`,
		`<number-flow data-value="1">1</number-flow>`,
		`<number-flow data-value="2">2</number-flow>`,
		`<number-flow data-value="3">3</number-flow>`,
		`id="name-error"`,
		`aria-describedby="name-error"`,
		`id="sockets-error"`,
		`id="cores-error"`,
		`id="threads-error"`,
		`id="disk-queues-error"`,
		`id="video-vram-error"`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("create wizard missing %s", want)
		}
	}
	if strings.Contains(body, "第一步选系统") {
		t.Fatal("create steps are still only a prose hint")
	}
	script, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	source := string(script)
	for _, want := range []string{
		"function fieldValueValid",
		"paintSteps",
		"showFieldError",
		"is-invalid",
		"is-done",
		"aria-current",
		"flow.update(value)",
		"prefers-reduced-motion: reduce",
		"error.textContent = ''",
		"field.placeholder = ''",
		"const clearCreateErrors",
		"clearFieldError(event.target)",
		"item.click()",
		"stepOverride = ''",
		"createForm.reset()",
		"event.key !== 'Escape'",
	} {
		if !strings.Contains(source, want) {
			t.Fatalf("create wizard script missing %s", want)
		}
	}
	css, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	style := string(css)
	for _, want := range []string{
		".create-steps { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr));",
		".create-steps li.is-current {",
		"box-shadow: inset 3px 0 0 var(--brand);",
		".create-steps li.is-done .create-step-index {",
		`.create-steps li.is-invalid .create-step-label::after { content: " · 未通过";`,
		".field-error-text { color: var(--bad);",
		"#vm-create-form .btn { min-height: 44px; }",
		"#vm-create-form .advanced-group summary { min-height: 60px; pointer-events: none; }",
		"#vm-create-form .advanced-group summary .summary-toggle { display: inline-flex; align-items: center; min-height: 44px; pointer-events: auto; }",
		"#vm-create-form .advanced-group summary .help-tip { pointer-events: auto; }",
		"#vm-create-form .help-tip { width: 44px; height: 44px; border-radius: 8px; padding: 0; }",
		"#vm-create-form input:not([type=checkbox]), #vm-create-form select, #vm-create-form textarea { min-height: 44px; }",
		"#vm-create-form .confirm { display: flex; align-items: center; gap: 10px; min-height: 44px;",
		".create-steps { grid-template-columns: 1fr; }",
	} {
		if !strings.Contains(style, want) {
			t.Fatalf("create wizard style missing %s", want)
		}
	}
}
