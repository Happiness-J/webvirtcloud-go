package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidLoaderType(t *testing.T) {
	if invalidLoaderType(`<domain><os><loader readonly="yes" type="pflash">/usr/share/OVMF/OVMF_CODE.fd</loader></os></domain>`) {
		t.Fatal("pflash is a usable loader type")
	}
	if invalidLoaderType(`<domain><os><loader type=" ROM " secure="yes"/></os></domain>`) {
		t.Fatal("trimmed rom is a usable loader type")
	}
	if invalidLoaderType(`<domain><os><loader type="Pflash" readonly="yes"/></os></domain>`) {
		t.Fatal("case is ignored for pflash")
	}
	if !invalidLoaderType(`<domain><os><loader type=""/></os></domain>`) {
		t.Fatal("empty type is not usable")
	}
	if !invalidLoaderType(`<domain><os><loader type="bios" readonly="yes"/></os></domain>`) {
		t.Fatal("bios is not rom or pflash")
	}
	if !invalidLoaderType(`<domain><os><loader type=" rom pflash "/></os></domain>`) {
		t.Fatal("combined values are not a single type")
	}
	if invalidLoaderType(`<domain><os><loader readonly="yes" secure="yes">/usr/share/OVMF/OVMF_CODE.fd</loader></os></domain>`) {
		t.Fatal("omitted type is not marked")
	}
	if invalidLoaderType(`<domain><os><nvram templateFormat="qcow2">/var/lib/libvirt/qemu/nvram/demo_VARS.fd</nvram></os></domain>`) {
		t.Fatal("nvram is not a loader type")
	}
	if invalidLoaderType(`<domain><os><loader readonly="maybe" secure="yes">/usr/share/OVMF/OVMF_CODE.fd</loader></os></domain>`) {
		t.Fatal("loader readonly is not a loader type")
	}
	if invalidLoaderType(`<domain><devices><disk device="disk"><driver name="qemu" type=""/></disk></devices></domain>`) {
		t.Fatal("disk driver type is not a loader")
	}
	if invalidLoaderType(`<domain><sysinfo><loader type=""/></sysinfo></domain>`) {
		t.Fatal("loader outside os is not marked")
	}
	if invalidLoaderType(`<domain></domain>`) {
		t.Fatal("domain without a loader is not marked")
	}
	if invalidLoaderType(`<domain><os><loader type="rom"></os>`) {
		t.Fatal("unreadable definition is not marked")
	}
	if invalidLoaderType("  ") {
		t.Fatal("blank definition is not marked")
	}
}

func TestVMDetailRendersInvalidLoaderType(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidLoaderType": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidloadertype", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明固件加载器类型", "loader", "不显示类型", "不改固件加载器", "data-tip", "没有写明固件加载器只读"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "/usr/share/OVMF") || strings.Contains(body, ">bios<") {
		t.Fatal("notice showed a loader path or type as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidloadertype", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 type") && strings.Contains(rendered.String(), "但仍没有可用类型") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有 loader 元素、没有 type 属性，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
