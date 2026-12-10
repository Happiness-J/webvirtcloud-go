package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHubsWithoutType(t *testing.T) {
	if hubsWithoutType(`<domain><devices></devices></domain>`) {
		t.Fatal("a guest without a hub was marked")
	}
	if hubsWithoutType(`<domain><devices><controller type="usb" model="qemu-xhci"></controller></devices></domain>`) {
		t.Fatal("a USB controller without a hub was marked")
	}
	if !hubsWithoutType(`<domain><devices><hub></hub></devices></domain>`) {
		t.Fatal("a hub without type was not marked")
	}
	if !hubsWithoutType(`<domain><devices><hub type=""></hub></devices></domain>`) {
		t.Fatal("blank hub type was not marked")
	}
	if !hubsWithoutType(`<domain><devices><hub type="  "></hub></devices></domain>`) {
		t.Fatal("padded blank hub type was not marked")
	}
	for _, value := range []string{"pci", "scsi", "virtio", "usb-hub"} {
		if !hubsWithoutType(`<domain><devices><controller type="usb" model="qemu-xhci"></controller><hub type="` + value + `"></hub></devices></domain>`) {
			t.Fatalf("hub type %q was not marked", value)
		}
	}
	for _, value := range []string{"usb", "USB", " usb "} {
		if hubsWithoutType(`<domain><devices><hub type="` + value + `"></hub></devices></domain>`) {
			t.Fatalf("known hub type %q was marked", value)
		}
	}
	if !hubsWithoutType(`<domain><devices><hub type="usb"></hub><hub type="pci"></hub></devices></domain>`) {
		t.Fatal("a second hub with an unknown type was not marked")
	}
	if hubsWithoutType("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if hubsWithoutType("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingHubType(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHubType": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghubtype", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明集线器类型", "hub", "type", "usb", "不改集线器", "data-tip", "没有写明 USB 控制器型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghubtype", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "类型已写成 usb") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
	if strings.Contains(rendered.String(), "这时集线器仍没有可用类型") {
		t.Fatal("empty data rendered the missing notice")
	}
}
