package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHubsWithoutAddress(t *testing.T) {
	if hubsWithoutAddress(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a hub was marked")
	}
	if hubsWithoutAddress(`<domain><devices><controller type="usb" model="qemu-xhci"></controller></devices></domain>`) != nil {
		t.Fatal("USB controller was marked as a hub")
	}
	missing := hubsWithoutAddress(`<domain><devices><hub type="usb"></hub></devices></domain>`)
	if len(missing) != 1 || missing[0].Type != "usb" {
		t.Fatalf("hub without an address type was not marked: %#v", missing)
	}
	blank := hubsWithoutAddress(`<domain><devices><hub type="usb"><address type="  "></address></hub></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "usb" {
		t.Fatal("blank address type was not marked")
	}
	unnamed := hubsWithoutAddress(`<domain><devices><hub></hub></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Type != "" {
		t.Fatal("hub without a type or address was not marked")
	}
	if hubsWithoutAddress(`<domain><devices><hub type="pci"><address type="usb"></address></hub></devices></domain>`) != nil {
		t.Fatal("hub with an address type was marked")
	}
	mixed := hubsWithoutAddress(`<domain><devices><hub type="usb"><address type="usb"></address></hub><hub type="pci"></hub></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "pci" {
		t.Fatal("one unset address among addressed hubs was not marked")
	}
	if hubsWithoutAddress(`<domain><devices><input type="tablet" bus="usb"></input></devices></domain>`) != nil {
		t.Fatal("input device was marked as a hub")
	}
	if hubsWithoutAddress("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if hubsWithoutAddress("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingHubAddress(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHubAddresses": []missingHubAddress{{Type: "usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghubaddress", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明集线器地址", "address type", "不改集线器", "data-tip", "没有写明集线器类型", "usb", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghubaddress", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些集线器没有填写 address type") {
		t.Fatal("empty data rendered the missing notice")
	}
}
