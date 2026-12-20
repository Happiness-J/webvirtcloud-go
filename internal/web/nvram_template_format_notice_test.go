package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidNVRAMTemplateFormat(t *testing.T) {
	if invalidNVRAMTemplateFormat(`<domain><os><nvram template="/usr/share/OVMF/OVMF_VARS.fd" templateFormat="raw">/var/lib/libvirt/qemu/nvram/demo_VARS.fd</nvram></os></domain>`) {
		t.Fatal("raw is a usable nvram template format")
	}
	if invalidNVRAMTemplateFormat(`<domain><os><nvram templateFormat=" QCOW2 ">/var/lib/libvirt/qemu/nvram/demo_VARS.qcow2</nvram></os></domain>`) {
		t.Fatal("trimmed qcow2 is a usable nvram template format")
	}
	if invalidNVRAMTemplateFormat(`<domain><os><nvram templateFormat="Raw" format="raw"/></os></domain>`) {
		t.Fatal("case is ignored for raw")
	}
	if !invalidNVRAMTemplateFormat(`<domain><os><nvram templateFormat=""/></os></domain>`) {
		t.Fatal("empty templateFormat is not usable")
	}
	if !invalidNVRAMTemplateFormat(`<domain><os><nvram templateFormat="qed" format="raw"/></os></domain>`) {
		t.Fatal("qed is not raw or qcow2")
	}
	if !invalidNVRAMTemplateFormat(`<domain><os><nvram templateFormat=" raw qcow2 "/></os></domain>`) {
		t.Fatal("combined values are not a single format")
	}
	if invalidNVRAMTemplateFormat(`<domain><os><nvram template="/usr/share/OVMF/OVMF_VARS.fd">/var/lib/libvirt/qemu/nvram/demo_VARS.fd</nvram></os></domain>`) {
		t.Fatal("omitted templateFormat is not marked")
	}
	if invalidNVRAMTemplateFormat(`<domain><os><nvram format="vmdk">/var/lib/libvirt/qemu/nvram/demo_VARS.fd</nvram></os></domain>`) {
		t.Fatal("nvram format is not a template format")
	}
	if invalidNVRAMTemplateFormat(`<domain><os><loader readonly="yes" secure="yes" type="pflash">/usr/share/OVMF/OVMF_CODE.fd</loader></os></domain>`) {
		t.Fatal("loader secure is not an nvram template format")
	}
	if invalidNVRAMTemplateFormat(`<domain><devices><disk device="disk"><driver name="qemu" type="qcow2" templateFormat=""/></disk></devices></domain>`) {
		t.Fatal("disk driver is not nvram")
	}
	if invalidNVRAMTemplateFormat(`<domain><sysinfo><nvram templateFormat=""/></sysinfo></domain>`) {
		t.Fatal("nvram outside os is not marked")
	}
	if invalidNVRAMTemplateFormat(`<domain></domain>`) {
		t.Fatal("domain without nvram is not marked")
	}
	if invalidNVRAMTemplateFormat(`<domain><os><nvram templateFormat="raw"></os>`) {
		t.Fatal("unreadable definition is not marked")
	}
	if invalidNVRAMTemplateFormat("  ") {
		t.Fatal("blank definition is not marked")
	}
}

func TestVMDetailRendersInvalidNVRAMTemplateFormat(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidNVRAMTemplateFormat": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnvramtemplateformat", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明固件变量模板格式", "nvram", "templateFormat", "不显示格式", "不改固件变量", "data-tip", "没有写明固件加载器安全启动"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "/usr/share/OVMF") || strings.Contains(body, ">qed<") || strings.Contains(body, "secure-boot") {
		t.Fatal("notice showed a path, format, or firmware feature as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnvramtemplateformat", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "定义读不到") {
		t.Fatal(rendered.String())
	}
}
