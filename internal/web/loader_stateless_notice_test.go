package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidLoaderStateless(t *testing.T) {
	if invalidLoaderStateless(`<domain><os><loader readonly="yes" secure="yes" stateless="yes" type="pflash">/usr/share/OVMF/OVMF_CODE.fd</loader></os></domain>`) {
		t.Fatal("yes is a usable loader stateless switch")
	}
	if invalidLoaderStateless(`<domain><os><loader stateless=" NO " type="rom"/></os></domain>`) {
		t.Fatal("trimmed no is a usable loader stateless switch")
	}
	if invalidLoaderStateless(`<domain><os><loader stateless="Yes" secure="yes"/></os></domain>`) {
		t.Fatal("case is ignored for yes")
	}
	if !invalidLoaderStateless(`<domain><os><loader stateless=""/></os></domain>`) {
		t.Fatal("empty stateless is not usable")
	}
	if !invalidLoaderStateless(`<domain><os><loader stateless="maybe" type="pflash"/></os></domain>`) {
		t.Fatal("maybe is not yes or no")
	}
	if !invalidLoaderStateless(`<domain><os><loader stateless=" yes no "/></os></domain>`) {
		t.Fatal("combined values are not a single switch")
	}
	if invalidLoaderStateless(`<domain><os><loader type="pflash" secure="yes">/usr/share/OVMF/OVMF_CODE.fd</loader></os></domain>`) {
		t.Fatal("omitted stateless is not marked")
	}
	if invalidLoaderStateless(`<domain><os><loader secure="maybe" type="pflash" stateless="no"/></os></domain>`) {
		t.Fatal("a usable stateless switch is not the secure switch")
	}
	if invalidLoaderStateless(`<domain><os><nvram templateFormat="qcow2">/var/lib/libvirt/qemu/nvram/demo_VARS.fd</nvram></os></domain>`) {
		t.Fatal("nvram is not a loader stateless switch")
	}
	if invalidLoaderStateless(`<domain><devices><disk device="cdrom"><driver name="qemu" type="raw" stateless=""/></disk></devices></domain>`) {
		t.Fatal("disk driver is not a loader")
	}
	if invalidLoaderStateless(`<domain><sysinfo><loader stateless=""/></sysinfo></domain>`) {
		t.Fatal("loader outside os is not marked")
	}
	if invalidLoaderStateless(`<domain></domain>`) {
		t.Fatal("domain without a loader is not marked")
	}
	if invalidLoaderStateless(`<domain><os><loader stateless="yes"></os>`) {
		t.Fatal("unreadable definition is not marked")
	}
	if invalidLoaderStateless("  ") {
		t.Fatal("blank definition is not marked")
	}
}

func TestVMDetailRendersInvalidLoaderStateless(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidLoaderStateless": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidloaderstateless", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明固件加载器无状态", "loader", "stateless", "不显示开关", "不改固件加载器", "data-tip", "没有写明固件加载器安全启动"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "/usr/share/OVMF") || strings.Contains(body, ">maybe<") || strings.Contains(body, "stateless=") {
		t.Fatal("notice showed a loader path or switch as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidloaderstateless", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 stateless") && strings.Contains(rendered.String(), "但仍没有可用无状态开关") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有 loader 元素、没有 stateless 属性，或这台虚拟机的定义读不到。") {
		t.Fatal("empty data omitted the quiet state")
	}
}
