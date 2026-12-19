package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidLoaderReadonly(t *testing.T) {
	if invalidLoaderReadonly(`<domain><os><loader readonly="yes" type="pflash">/usr/share/OVMF/OVMF_CODE.fd</loader></os></domain>`) {
		t.Fatal("yes is a usable loader readonly switch")
	}
	if invalidLoaderReadonly(`<domain><os><loader readonly=" NO " secure="yes"/></os></domain>`) {
		t.Fatal("trimmed no is a usable loader readonly switch")
	}
	if invalidLoaderReadonly(`<domain><os><loader readonly="Yes" type="rom"/></os></domain>`) {
		t.Fatal("case is ignored for yes")
	}
	if !invalidLoaderReadonly(`<domain><os><loader readonly=""/></os></domain>`) {
		t.Fatal("empty readonly is not usable")
	}
	if !invalidLoaderReadonly(`<domain><os><loader readonly="maybe" type="pflash"/></os></domain>`) {
		t.Fatal("maybe is not yes or no")
	}
	if !invalidLoaderReadonly(`<domain><os><loader readonly=" yes no "/></os></domain>`) {
		t.Fatal("combined values are not a single switch")
	}
	if invalidLoaderReadonly(`<domain><os><loader type="pflash" secure="yes">/usr/share/OVMF/OVMF_CODE.fd</loader></os></domain>`) {
		t.Fatal("omitted readonly is not marked")
	}
	if invalidLoaderReadonly(`<domain><os><nvram>/var/lib/libvirt/qemu/nvram/demo_VARS.fd</nvram></os></domain>`) {
		t.Fatal("nvram is not a loader readonly switch")
	}
	if invalidLoaderReadonly(`<domain><os><firmware><feature enabled="yes" name="secure-boot"/></firmware></os></domain>`) {
		t.Fatal("firmware feature name is not a loader readonly switch")
	}
	if invalidLoaderReadonly(`<domain><devices><disk device="cdrom"><driver name="qemu" type="raw" readonly=""/></disk></devices></domain>`) {
		t.Fatal("disk driver readonly is not a loader")
	}
	if invalidLoaderReadonly(`<domain><sysinfo><loader readonly=""/></sysinfo></domain>`) {
		t.Fatal("loader outside os is not marked")
	}
	if invalidLoaderReadonly(`<domain></domain>`) {
		t.Fatal("domain without a loader is not marked")
	}
	if invalidLoaderReadonly(`<domain><os><loader readonly="yes"></os>`) {
		t.Fatal("unreadable definition is not marked")
	}
	if invalidLoaderReadonly("  ") {
		t.Fatal("blank definition is not marked")
	}
}

func TestVMDetailRendersInvalidLoaderReadonly(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidLoaderReadonly": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidloaderreadonly", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明固件加载器只读", "loader", "不显示开关", "不改固件加载器", "data-tip", "没有写明固件功能名称"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "/usr/share/OVMF") || strings.Contains(body, ">maybe<") {
		t.Fatal("notice showed a loader path or switch as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidloaderreadonly", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 readonly") && strings.Contains(rendered.String(), "但仍没有可用只读开关") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有 loader 元素、没有 readonly 属性，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
