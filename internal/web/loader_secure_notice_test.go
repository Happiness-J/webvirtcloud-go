package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidLoaderSecure(t *testing.T) {
	if invalidLoaderSecure(`<domain><os><loader readonly="yes" secure="yes" type="pflash">/usr/share/OVMF/OVMF_CODE.fd</loader></os></domain>`) {
		t.Fatal("yes is a usable loader secure switch")
	}
	if invalidLoaderSecure(`<domain><os><loader secure=" NO " type="rom"/></os></domain>`) {
		t.Fatal("trimmed no is a usable loader secure switch")
	}
	if invalidLoaderSecure(`<domain><os><loader secure="Yes" readonly="yes"/></os></domain>`) {
		t.Fatal("case is ignored for yes")
	}
	if !invalidLoaderSecure(`<domain><os><loader secure=""/></os></domain>`) {
		t.Fatal("empty secure is not usable")
	}
	if !invalidLoaderSecure(`<domain><os><loader secure="maybe" type="pflash"/></os></domain>`) {
		t.Fatal("maybe is not yes or no")
	}
	if !invalidLoaderSecure(`<domain><os><loader secure=" yes no "/></os></domain>`) {
		t.Fatal("combined values are not a single switch")
	}
	if invalidLoaderSecure(`<domain><os><loader type="pflash" readonly="yes">/usr/share/OVMF/OVMF_CODE.fd</loader></os></domain>`) {
		t.Fatal("omitted secure is not marked")
	}
	if invalidLoaderSecure(`<domain><os><nvram templateFormat="qcow2">/var/lib/libvirt/qemu/nvram/demo_VARS.fd</nvram></os></domain>`) {
		t.Fatal("nvram is not a loader secure switch")
	}
	if invalidLoaderSecure(`<domain><os><loader type="bios" readonly="yes">/usr/share/OVMF/OVMF_CODE.fd</loader></os></domain>`) {
		t.Fatal("loader type is not a loader secure switch")
	}
	if invalidLoaderSecure(`<domain><os><firmware><feature enabled="yes" name="secure-boot"/></firmware></os></domain>`) {
		t.Fatal("firmware feature is not a loader secure switch")
	}
	if invalidLoaderSecure(`<domain><devices><disk device="cdrom"><driver name="qemu" type="raw" secure=""/></disk></devices></domain>`) {
		t.Fatal("disk driver is not a loader")
	}
	if invalidLoaderSecure(`<domain><sysinfo><loader secure=""/></sysinfo></domain>`) {
		t.Fatal("loader outside os is not marked")
	}
	if invalidLoaderSecure(`<domain></domain>`) {
		t.Fatal("domain without a loader is not marked")
	}
	if invalidLoaderSecure(`<domain><os><loader secure="yes"></os>`) {
		t.Fatal("unreadable definition is not marked")
	}
	if invalidLoaderSecure("  ") {
		t.Fatal("blank definition is not marked")
	}
}

func TestVMDetailRendersInvalidLoaderSecure(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidLoaderSecure": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidloadersecure", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明固件加载器安全启动", "loader", "不显示开关", "不改固件加载器", "data-tip", "没有写明固件加载器类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "/usr/share/OVMF") || strings.Contains(body, ">maybe<") || strings.Contains(body, "secure-boot") {
		t.Fatal("notice showed a loader path, switch, or firmware feature as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidloadersecure", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 secure") && strings.Contains(rendered.String(), "但仍没有可用安全启动开关") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有 loader 元素、没有 secure 属性，或这台虚拟机的定义读不到。") {
		t.Fatal("empty data omitted the quiet state")
	}
}
