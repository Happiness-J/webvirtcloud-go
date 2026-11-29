package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFirmwareOSMismatchLinuxBIOS(t *testing.T) {
	xmlText := `<domain>
		<metadata><libosinfo:libosinfo xmlns:libosinfo="http://libosinfo.org/xmlns/libvirt/domain/1.0">
			<libosinfo:os id="http://linux2022"/>
		</libosinfo:libosinfo></metadata>
		<os><type arch="x86_64" machine="pc">hvm</type></os>
	</domain>`
	got := firmwareOSMismatch(xmlText)
	if got == nil || got.OS != "Linux" || got.Current != "BIOS" || got.Recommend != "UEFI" {
		t.Fatalf("mismatch = %#v", got)
	}
}

func TestFirmwareOSMismatchSkipsUEFIAndBSD(t *testing.T) {
	uefi := `<domain><os firmware="efi"><type arch="x86_64" machine="pc-q35">hvm</type>
		<loader type="pflash">OVMF_CODE.fd</loader></os>
		<metadata><os id="linux2022"/></metadata></domain>`
	if got := firmwareOSMismatch(uefi); got != nil {
		t.Fatalf("uefi flagged: %#v", got)
	}
	bsd := `<domain><os><type machine="pc-q35">hvm</type></os>
		<metadata><os id="freebsd13.0"/></metadata></domain>`
	if got := firmwareOSMismatch(bsd); got != nil {
		t.Fatalf("bsd flagged: %#v", got)
	}
	unknown := `<domain><os><type>hvm</type></os></domain>`
	if got := firmwareOSMismatch(unknown); got != nil {
		t.Fatalf("unknown flagged: %#v", got)
	}
	windows := `<domain><os><type>hvm</type><loader type="rom">bios.bin</loader></os>
		<metadata><os id="win2k22"/></metadata></domain>`
	got := firmwareOSMismatch(windows)
	if got == nil || got.OS != "Windows" {
		t.Fatalf("windows = %#v", got)
	}
}

func TestVMDetailRendersFirmwareMismatch(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"FirmwareGap": &firmwareMismatch{OS: "Linux", Current: "BIOS", Recommend: "UEFI"},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "firmwaregap", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"固件不一致", "Linux", "BIOS", "UEFI", "不改固件"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
}
