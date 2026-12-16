package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidUSBVendor(t *testing.T) {
	if hostdevsWithInvalidUSBVendor(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	for _, value := range []string{"0x1234", "0Xab", "f", "00ff", " 0x1a2b "} {
		if hostdevsWithInvalidUSBVendor(`<domain><devices><hostdev mode="subsystem" type="usb" managed="yes"><source><vendor id="`+value+`"/><product id="0x5678"/></source></hostdev></devices></domain>`) != nil {
			t.Fatalf("usable vendor id %q was marked", value)
		}
	}
	if hostdevsWithInvalidUSBVendor(`<domain><devices><hostdev type=" USB "><source guestReset="on"><product id="0x5678"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted vendor was marked")
	}
	blank := hostdevsWithInvalidUSBVendor(`<domain><devices><hostdev type="usb"><source><vendor id=""/><product id="0x5678"/></source></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "usb" {
		t.Fatalf("blank vendor id = %+v", blank)
	}
	spaces := hostdevsWithInvalidUSBVendor(`<domain><devices><hostdev type=" USB "><source><vendor id="   "/></source></hostdev></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "USB" {
		t.Fatalf("space-only vendor id = %+v", spaces)
	}
	missingID := hostdevsWithInvalidUSBVendor(`<domain><devices><hostdev type="usb"><source><vendor></vendor></source></hostdev></devices></domain>`)
	if missingID != nil {
		t.Fatalf("vendor without id was marked: %+v", missingID)
	}
	longID := hostdevsWithInvalidUSBVendor(`<domain><devices><hostdev type="usb"><source><vendor id="0x12345"/></source></hostdev></devices></domain>`)
	if len(longID) != 1 || longID[0].Type != "usb" {
		t.Fatalf("five digit vendor id = %+v", longID)
	}
	other := hostdevsWithInvalidUSBVendor(`<domain><devices><hostdev type="usb"><source><vendor id="maybe"/></source></hostdev></devices></domain>`)
	if len(other) != 1 || other[0].Type != "usb" {
		t.Fatalf("unknown vendor id = %+v", other)
	}
	mixed := hostdevsWithInvalidUSBVendor(`<domain><devices><hostdev type="usb"><source><vendor id="0x1234"/></source></hostdev><hostdev type="usb"><source><vendor id=""/></source></hostdev><hostdev type="usb"><source><product id="0x5678"/></source></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "usb" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithInvalidUSBVendor(`<domain><devices><hostdev type="pci"><source><vendor id=""/><address domain="0x0000" bus="0x00" slot="0x02" function="0x0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("pci vendor was marked")
	}
	if hostdevsWithInvalidUSBVendor(`<domain><devices><hostdev type="usb" id=""><source><address bus="1" device="2"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("hostdev id was treated as a vendor id")
	}
	if hostdevsWithInvalidUSBVendor(`<domain><devices><hostdev type="usb"><source id="maybe"><address bus="1" device="2"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("source id was treated as a vendor id")
	}
	if hostdevsWithInvalidUSBVendor(`<domain><devices><redirdev type="tcp"><source><vendor id="maybe"/></source></redirdev></devices></domain>`) != nil {
		t.Fatal("redirection vendor was marked as a host device")
	}
	if hostdevsWithInvalidUSBVendor(`<domain><devices><redirfilter><usbdev class="0x08" vendor="" product="0x5678" version="-1" allow="no"/></redirfilter></devices></domain>`) != nil {
		t.Fatal("redirection filter vendor was marked")
	}
	if hostdevsWithInvalidUSBVendor("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithInvalidUSBVendor("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevUSBVendor(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevUSBVendor": []missingHostdevUSBVendor{{Type: "usb"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevusbvendor", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{
		"没有写明直通设备 USB 厂商",
		"没有 vendor 元素不标",
		"不是 USB 直通不标",
		"1 到 4 位十六进制",
		"没有写明直通设备来宾复位",
		"不显示编号",
		"不改设备",
		"<code>usb</code>",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in %s", want, body)
		}
	}
	if strings.Contains(body, "0x1234") || strings.Contains(body, "maybe") {
		t.Fatalf("vendor notice shows an identifier: %s", body)
	}

	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevusbvendor", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 vendor id") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备 USB 厂商已是可选 0x 加 1 到 4 位十六进制，没有填写 vendor，不是 USB 直通，没有直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
