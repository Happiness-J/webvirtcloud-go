package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHubsWithMissingAddressDetail(t *testing.T) {
	if hubsWithMissingAddressDetail(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a hub was marked")
	}
	if hubsWithMissingAddressDetail(`<domain><devices><hub type="usb"></hub></devices></domain>`) != nil {
		t.Fatal("omitted address was marked")
	}
	if hubsWithMissingAddressDetail(`<domain><devices><hub type="usb"><address></address></hub></devices></domain>`) != nil {
		t.Fatal("address without a type was marked")
	}
	if hubsWithMissingAddressDetail(`<domain><devices><hub type="usb"><address type="" bus=""></address></hub></devices></domain>`) != nil {
		t.Fatal("empty address type was marked")
	}
	if hubsWithMissingAddressDetail(`<domain><devices><hub type="usb"><address type="other" bus=""></address></hub></devices></domain>`) != nil {
		t.Fatal("unknown address type was marked")
	}
	if hubsWithMissingAddressDetail(`<domain><devices><hub type="usb"><address type=" usb " bus=""></address></hub></devices></domain>`) != nil {
		t.Fatal("spaced address type was marked")
	}
	for _, value := range []string{"pci", "drive", "spapr-vio", "ccw", "isa", "virtio-mmio", "dimm", "unassigned"} {
		if hubsWithMissingAddressDetail(`<domain><devices><hub type="usb"><address type="`+value+`"></address></hub></devices></domain>`) != nil {
			t.Fatalf("address type %q without a required detail was marked", value)
		}
	}
	usb := hubsWithMissingAddressDetail(`<domain><devices><hub type="usb"><address type="usb"></address></hub></devices></domain>`)
	if len(usb) != 1 || usb[0].Type != "usb" {
		t.Fatalf("usb without bus: %+v", usb)
	}
	blankBus := hubsWithMissingAddressDetail(`<domain><devices><hub type="usb"><address type="usb" bus="   "></address></hub></devices></domain>`)
	if len(blankBus) != 1 || blankBus[0].Type != "usb" {
		t.Fatalf("blank usb bus: %+v", blankBus)
	}
	if hubsWithMissingAddressDetail(`<domain><devices><hub type="usb"><address type="usb" bus="0"></address></hub></devices></domain>`) != nil {
		t.Fatal("usb address with a bus was marked")
	}
	serial := hubsWithMissingAddressDetail(`<domain><devices><hub type="usb"><address type="virtio-serial" bus="0" port="1"></address></hub></devices></domain>`)
	if len(serial) != 1 || serial[0].Type != "usb" {
		t.Fatalf("virtio-serial without controller: %+v", serial)
	}
	blankController := hubsWithMissingAddressDetail(`<domain><devices><hub type="usb"><address type="ccid" controller="  "></address></hub></devices></domain>`)
	if len(blankController) != 1 || blankController[0].Type != "usb" {
		t.Fatalf("blank ccid controller: %+v", blankController)
	}
	if hubsWithMissingAddressDetail(`<domain><devices><hub type="usb"><address type="ccid" controller="0"></address></hub></devices></domain>`) != nil {
		t.Fatal("ccid address with a controller was marked")
	}
	if hubsWithMissingAddressDetail(`<domain><devices><hub type="usb"><address type="virtio-serial" controller="1"></address></hub></devices></domain>`) != nil {
		t.Fatal("virtio-serial address with a controller was marked")
	}
	unnamed := hubsWithMissingAddressDetail(`<domain><devices><hub><address type="usb" bus=""></address></hub></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Type != "" {
		t.Fatalf("unnamed: %+v", unnamed)
	}
	mixed := hubsWithMissingAddressDetail(`<domain><devices><hub type="usb"><address type="usb" bus="1"></address></hub><hub type="usb"></hub><hub type="usb"><address type="ccid"></address></hub></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "usb" {
		t.Fatalf("one empty detail among hubs: %+v", mixed)
	}
	if hubsWithMissingAddressDetail(`<domain><devices><hub type="usb" bus=""><address type="pci"></address></hub></devices></domain>`) != nil {
		t.Fatal("hub bus was treated as an address detail")
	}
	if hubsWithMissingAddressDetail(`<domain><devices><sound model="ich9"><address type="usb"></address></sound></devices></domain>`) != nil {
		t.Fatal("sound address detail was marked as a hub")
	}
	if hubsWithMissingAddressDetail(`<domain><devices><hub type="usb"><address type="usb" bus="0"><address type="usb"></address></address></hub></devices></domain>`) != nil {
		t.Fatal("nested address was treated as the hub address")
	}
	if hubsWithMissingAddressDetail(`<domain><devices><interface type="bridge"><address type="usb"></address></interface><hub type="usb"><address type="pci"></address></hub></devices></domain>`) != nil {
		t.Fatal("interface address detail was treated as the hub address detail")
	}
	if hubsWithMissingAddressDetail(`<domain><hub type="usb"><address type="usb"></address></hub></domain>`) != nil {
		t.Fatal("hub outside devices was marked")
	}
	if hubsWithMissingAddressDetail("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hubsWithMissingAddressDetail("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingHubAddressDetail(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHubAddressDetails": []missingHubAddressDetail{{Type: "usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghubaddressdetail", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明集线器地址细节", "usb", "virtio-serial", "ccid", "controller", "不改集线器", "不显示地址细节", "data-tip", "没有写明集线器地址", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, `bus=""`) || strings.Contains(body, `controller=""`) {
		t.Fatal("rendered notice showed an address detail")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghubaddressdetail", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "集线器地址细节已写明或已省略") {
		t.Fatalf("quiet state: %s", rendered.String())
	}
}
