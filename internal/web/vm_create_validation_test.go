package web

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"webvirtcloud-go/internal/config"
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
