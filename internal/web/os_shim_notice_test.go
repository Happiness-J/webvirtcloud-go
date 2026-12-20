package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidOSShim(t *testing.T) {
	if invalidOSShim(`<domain><os><shim>/usr/lib/shim/shimx64.efi</shim></os></domain>`) {
		t.Fatal("non-empty shim is usable")
	}
	if invalidOSShim(`<domain><os><shim> shimx64.efi </shim></os></domain>`) {
		t.Fatal("padded non-empty shim is usable")
	}
	if !invalidOSShim(`<domain><os><shim></shim></os></domain>`) {
		t.Fatal("empty shim is not usable")
	}
	if !invalidOSShim(`<domain><os><shim>   </shim></os></domain>`) {
		t.Fatal("blank shim is not usable")
	}
	if invalidOSShim(`<domain><os><type arch="x86_64">hvm</type></os></domain>`) {
		t.Fatal("omitted shim is not marked")
	}
	if invalidOSShim(`<domain><os><root></root></os></domain>`) {
		t.Fatal("an unusable root device is not the shim")
	}
	if invalidOSShim(`<domain><os><shim>shimx64.efi</shim><root></root></os></domain>`) {
		t.Fatal("a usable shim is not the root device")
	}
	if invalidOSShim(`<domain><devices><disk device="disk"><source file="/var/lib/libvirt/images/demo.qcow2"/><shim></shim></disk></devices></domain>`) {
		t.Fatal("a shim outside os is not marked")
	}
	if invalidOSShim(`<domain><os><bootloader><shim></shim></bootloader></os></domain>`) {
		t.Fatal("a nested shim is not the shim")
	}
	if !invalidOSShim(`<domain><os><shim>shimx64.efi</shim><shim></shim></os></domain>`) {
		t.Fatal("one empty shim among usable shims was missed")
	}
	if invalidOSShim(`<domain></domain>`) {
		t.Fatal("domain without a shim is not marked")
	}
	if invalidOSShim(`<domain><os><shim>shimx64.efi</os>`) {
		t.Fatal("unreadable definition is not marked")
	}
	if invalidOSShim("  ") {
		t.Fatal("blank definition is not marked")
	}
}

func TestVMDetailRendersInvalidOSShim(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidOSShim": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidosshim", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 shim", "os", "shim", "非空字符串", "不显示内容", "不改 shim", "data-tip", "没有写明根设备"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "shimx64") || strings.Contains(body, "/usr/lib") {
		t.Fatal("notice showed shim content as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidosshim", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已有 shim") && strings.Contains(rendered.String(), "但仍没有可用 shim") {
		t.Fatal("clear state used the warning")
	}
	if !strings.Contains(rendered.String(), "没有 shim 元素，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state missing", rendered.String())
	}
}
