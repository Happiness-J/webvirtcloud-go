package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidUSBProduct(t *testing.T) {
	if hostdevsWithInvalidUSBProduct(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	for _, value := range []string{"0x5678", "0Xab", "f", "00ff", " 0x1a2b "} {
		if hostdevsWithInvalidUSBProduct(`<domain><devices><hostdev mode="subsystem" type="usb" managed="yes"><source><vendor id="0x1234"/><product id="`+value+`"/></source></hostdev></devices></domain>`) != nil {
			t.Fatalf("usable product id %q was marked", value)
		}
	}
	if hostdevsWithInvalidUSBProduct(`<domain><devices><hostdev type=" USB "><source guestReset="on"><vendor id="0x1234"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted product was marked")
	}
	blank := hostdevsWithInvalidUSBProduct(`<domain><devices><hostdev type="usb"><source><vendor id="0x1234"/><product id=""/></source></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "usb" {
		t.Fatalf("blank product id = %+v", blank)
	}
	spaces := hostdevsWithInvalidUSBProduct(`<domain><devices><hostdev type=" USB "><source><product id="   "/></source></hostdev></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "USB" {
		t.Fatalf("space-only product id = %+v", spaces)
	}
	missingID := hostdevsWithInvalidUSBProduct(`<domain><devices><hostdev type="usb"><source><product></product></source></hostdev></devices></domain>`)
	if missingID != nil {
		t.Fatalf("product without id was marked: %+v", missingID)
	}
	longID := hostdevsWithInvalidUSBProduct(`<domain><devices><hostdev type="usb"><source><product id="0x12345"/></source></hostdev></devices></domain>`)
	if len(longID) != 1 || longID[0].Type != "usb" {
		t.Fatalf("five digit product id = %+v", longID)
	}
	other := hostdevsWithInvalidUSBProduct(`<domain><devices><hostdev type="usb"><source><product id="maybe"/></source></hostdev></devices></domain>`)
	if len(other) != 1 || other[0].Type != "usb" {
		t.Fatalf("unknown product id = %+v", other)
	}
	mixed := hostdevsWithInvalidUSBProduct(`<domain><devices><hostdev type="usb"><source><product id="0x5678"/></source></hostdev><hostdev type="usb"><source><product id=""/></source></hostdev><hostdev type="usb"><source><vendor id="0x1234"/></source></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "usb" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithInvalidUSBProduct(`<domain><devices><hostdev type="pci"><source><product id=""/><address domain="0x0000" bus="0x00" slot="0x02" function="0x0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("pci product was marked")
	}
	if hostdevsWithInvalidUSBProduct(`<domain><devices><hostdev type="usb" id=""><source><address bus="1" device="2"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("hostdev id was treated as a product id")
	}
	if hostdevsWithInvalidUSBProduct(`<domain><devices><hostdev type="usb"><source id="maybe"><address bus="1" device="2"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("source id was treated as a product id")
	}
	if hostdevsWithInvalidUSBProduct(`<domain><devices><redirdev type="tcp"><source><product id="maybe"/></source></redirdev></devices></domain>`) != nil {
		t.Fatal("redirection product was marked as a host device")
	}
	if hostdevsWithInvalidUSBProduct(`<domain><devices><redirfilter><usbdev class="0x08" vendor="0x1234" product="" version="-1" allow="no"/></redirfilter></devices></domain>`) != nil {
		t.Fatal("redirection filter product was marked")
	}
	if hostdevsWithInvalidUSBProduct("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithInvalidUSBProduct("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevUSBProduct(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevUSBProduct": []missingHostdevUSBProduct{{Type: "usb"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevusbproduct", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{
		"没有写明直通设备 USB 产品",
		"没有 product 元素不标",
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
	if strings.Contains(body, "0x5678") || strings.Contains(body, "maybe") {
		t.Fatalf("product notice shows an identifier: %s", body)
	}

	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevusbproduct", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 product id") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备 USB 产品已是可选 0x 加 1 到 4 位十六进制，没有填写 product，不是 USB 直通，没有直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
