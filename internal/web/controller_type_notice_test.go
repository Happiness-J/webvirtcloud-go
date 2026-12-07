package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestControllersWithoutType(t *testing.T) {
	if controllersWithoutType(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a controller was marked")
	}
	if !controllersWithoutType(`<domain><devices><controller model="virtio-scsi"></controller></devices></domain>`) {
		t.Fatal("controller without a type was not marked")
	}
	if !controllersWithoutType(`<domain><devices><controller type="other"></controller></devices></domain>`) {
		t.Fatal("unknown type was not marked")
	}
	for _, kind := range []string{"usb", "pci", "scsi", "virtio-serial", "ide"} {
		if controllersWithoutType(`<domain><devices><controller type="` + kind + `" model="virtio-scsi"></controller></devices></domain>`) {
			t.Fatalf("%s was marked", kind)
		}
	}
	if controllersWithoutType("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if controllersWithoutType("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingControllerType(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingControllerType": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollertype", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明控制器类型", "type", "不改控制器", "data-tip", "没有写明 SCSI 控制器型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollertype", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有控制器") {
		t.Fatal("empty data rendered the missing notice")
	}
}
