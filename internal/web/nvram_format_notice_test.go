package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidNVRAMFormat(t *testing.T) {
	if invalidNVRAMFormat(`<domain><os><nvram format="raw">/var/lib/libvirt/qemu/nvram/demo_VARS.fd</nvram></os></domain>`) {
		t.Fatal("raw is a usable nvram format")
	}
	if invalidNVRAMFormat(`<domain><os><nvram format=" QCOW2 ">/var/lib/libvirt/qemu/nvram/demo_VARS.qcow2</nvram></os></domain>`) {
		t.Fatal("trimmed qcow2 is a usable nvram format")
	}
	if invalidNVRAMFormat(`<domain><os><nvram format="Raw" templateFormat="qed"/></os></domain>`) {
		t.Fatal("case is ignored for raw")
	}
	if !invalidNVRAMFormat(`<domain><os><nvram format=""/></os></domain>`) {
		t.Fatal("empty format is not usable")
	}
	if !invalidNVRAMFormat(`<domain><os><nvram format="qed" templateFormat="raw"/></os></domain>`) {
		t.Fatal("qed is not raw or qcow2")
	}
	if !invalidNVRAMFormat(`<domain><os><nvram format=" raw qcow2 "/></os></domain>`) {
		t.Fatal("combined values are not a single format")
	}
	if invalidNVRAMFormat(`<domain><os><nvram>/var/lib/libvirt/qemu/nvram/demo_VARS.fd</nvram></os></domain>`) {
		t.Fatal("omitted format is not marked")
	}
	if invalidNVRAMFormat(`<domain><os><nvram templateFormat="vmdk">/var/lib/libvirt/qemu/nvram/demo_VARS.fd</nvram></os></domain>`) {
		t.Fatal("template format is not an nvram format")
	}
	if invalidNVRAMFormat(`<domain><os><loader readonly="yes" secure="yes" type="pflash">/usr/share/OVMF/OVMF_CODE.fd</loader></os></domain>`) {
		t.Fatal("loader is not an nvram format")
	}
	if invalidNVRAMFormat(`<domain><devices><disk device="disk"><driver name="qemu" type="qcow2" format=""/></disk></devices></domain>`) {
		t.Fatal("disk driver is not nvram")
	}
	if invalidNVRAMFormat(`<domain><sysinfo><nvram format=""/></sysinfo></domain>`) {
		t.Fatal("nvram outside os is not marked")
	}
	if invalidNVRAMFormat(`<domain></domain>`) {
		t.Fatal("domain without nvram is not marked")
	}
	if invalidNVRAMFormat(`<domain><os><nvram format="raw"></os>`) {
		t.Fatal("unreadable definition is not marked")
	}
	if invalidNVRAMFormat("  ") {
		t.Fatal("blank definition is not marked")
	}
}

func TestVMDetailRendersInvalidNVRAMFormat(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidNVRAMFormat": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnvramformat", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明固件变量格式", "nvram", "format", "不显示格式", "不改固件变量", "data-tip", "没有写明固件变量模板格式"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "/usr/share/OVMF") || strings.Contains(body, ">qed<") || strings.Contains(body, "templateFormat=") {
		t.Fatal("notice showed a path, format, or template format as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnvramformat", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "定义读不到") {
		t.Fatal(rendered.String())
	}
}
