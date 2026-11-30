package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInsecureUEFIBoot(t *testing.T) {
	uefiOff := `<domain><os firmware="efi"><loader type="pflash" readonly="yes">/usr/share/OVMF/OVMF_CODE.fd</loader></os></domain>`
	if !insecureUEFIBoot(uefiOff) {
		t.Fatal("UEFI without secure was not marked")
	}
	uefiBlank := `<domain><os firmware="efi"><loader type="pflash" secure="  ">OVMF_CODE.fd</loader></os></domain>`
	if !insecureUEFIBoot(uefiBlank) {
		t.Fatal("blank secure attribute was not marked")
	}
	uefiNo := `<domain><os firmware="efi"><loader secure="no" type="pflash">OVMF_CODE.fd</loader></os></domain>`
	if !insecureUEFIBoot(uefiNo) {
		t.Fatal("secure=no was not marked")
	}
	pflash := `<domain><os><loader type="pflash">OVMF_CODE.fd</loader></os></domain>`
	if !insecureUEFIBoot(pflash) {
		t.Fatal("pflash loader without secure was not marked")
	}
	secure := `<domain><os firmware="efi"><loader type="pflash" readonly="yes" secure="yes">OVMF_CODE.secboot.fd</loader></os></domain>`
	if insecureUEFIBoot(secure) {
		t.Fatal("secure=yes was marked")
	}
	secureUpper := `<domain><os firmware="efi"><loader secure="YES" type="pflash">OVMF_CODE.secboot.fd</loader></os></domain>`
	if insecureUEFIBoot(secureUpper) {
		t.Fatal("uppercase secure=yes was marked")
	}
	bios := `<domain><os><type arch="x86_64" machine="pc">hvm</type><boot dev="hd"/></os></domain>`
	if insecureUEFIBoot(bios) {
		t.Fatal("BIOS was marked")
	}
	if insecureUEFIBoot("<not") {
		t.Fatal("invalid XML was marked")
	}
	if insecureUEFIBoot("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersInsecureUEFI(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InsecureUEFI": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "insecureuefi", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"安全启动没有打开", "secure=", "不改固件", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "insecureuefi", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "安全启动已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
