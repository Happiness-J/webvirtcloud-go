package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestControllersWithoutIndex(t *testing.T) {
	if controllersWithoutIndex(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a controller was marked")
	}
	if controllersWithoutIndex(`<domain><devices><controller type="usb" model="qemu-xhci"></controller></devices></domain>`) {
		t.Fatal("omitted index was marked")
	}
	if controllersWithoutIndex(`<domain><devices><controller type="scsi" index="0"></controller></devices></domain>`) {
		t.Fatal("index zero was marked")
	}
	if !controllersWithoutIndex(`<domain><devices><controller type="usb" index="  "></controller></devices></domain>`) {
		t.Fatal("blank index was not marked")
	}
	if !controllersWithoutIndex(`<domain><devices><controller type="pci" index=""></controller></devices></domain>`) {
		t.Fatal("empty index was not marked")
	}
	if !controllersWithoutIndex(`<domain><devices><controller type="scsi" index="other"></controller></devices></domain>`) {
		t.Fatal("non-numeric index was not marked")
	}
	if !controllersWithoutIndex(`<domain><devices><controller type="sata" index="-1"></controller></devices></domain>`) {
		t.Fatal("negative index was not marked")
	}
	if controllersWithoutIndex(`<domain><devices><controller type="usb" index="2"></controller><controller type="scsi" index="0"></controller></devices></domain>`) {
		t.Fatal("known indexes were marked")
	}
	if !controllersWithoutIndex(`<domain><devices><controller type="usb" index="0"></controller><controller type="scsi" index=" "></controller></devices></domain>`) {
		t.Fatal("one blank index among known indexes was not marked")
	}
	if controllersWithoutIndex(`<domain><devices><controller index="1"></controller></devices></domain>`) {
		t.Fatal("known index without a type was marked")
	}
	if controllersWithoutIndex("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if controllersWithoutIndex("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingControllerIndex(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingControllerIndex": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollerindex", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明控制器索引", "index", "不改控制器", "data-tip", "没有写明控制器类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollerindex", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有控制器，但 index") {
		t.Fatal("empty data rendered the missing notice")
	}
}
