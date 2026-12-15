package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidGuestReset(t *testing.T) {
	if hostdevsWithInvalidGuestReset(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	if hostdevsWithInvalidGuestReset(`<domain><devices><hostdev mode="subsystem" type="usb" managed="yes"><source><vendor id="0x1234"/><product id="0x5678"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted guestReset was marked")
	}
	for _, value := range []string{"off", "uninitialized", "on", "OFF", "On"} {
		if hostdevsWithInvalidGuestReset(`<domain><devices><hostdev type="usb"><source guestReset="`+value+`"><vendor id="0x1234"/><product id="0x5678"/></source></hostdev></devices></domain>`) != nil {
			t.Fatalf("usable guestReset %q was marked", value)
		}
	}
	blank := hostdevsWithInvalidGuestReset(`<domain><devices><hostdev type="usb"><source guestReset=""><vendor id="0x1234"/><product id="0x5678"/></source></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "usb" {
		t.Fatalf("blank guestReset = %+v", blank)
	}
	if hostdevsWithInvalidGuestReset(`<domain><devices><hostdev type="USB"><source guestReset=" uninitialized "><vendor id="0x1234"/><product id="0x5678"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("trimmed guestReset was marked")
	}
	spaces := hostdevsWithInvalidGuestReset(`<domain><devices><hostdev type="usb"><source guestReset="  "></source></hostdev></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "usb" {
		t.Fatalf("space-only guestReset = %+v", spaces)
	}
	maybe := hostdevsWithInvalidGuestReset(`<domain><devices><hostdev type="usb"><source guestReset="maybe"></source></hostdev></devices></domain>`)
	if len(maybe) != 1 || maybe[0].Type != "usb" {
		t.Fatalf("unknown guestReset = %+v", maybe)
	}
	mixed := hostdevsWithInvalidGuestReset(`<domain><devices><hostdev type="usb"><source guestReset="on"></source></hostdev><hostdev type="usb"><source guestReset=""></source></hostdev><hostdev type="usb"><source></source></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "usb" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithInvalidGuestReset(`<domain><devices><hostdev type="pci" startupPolicy="optional"><source guestReset="" writeFiltering="yes"><address domain="0x0000" bus="0x00" slot="0x02" function="0x0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("pci source guestReset was marked")
	}
	if hostdevsWithInvalidGuestReset(`<domain><devices><hostdev type="usb"><source><address guestReset="" bus="1" device="2"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("nested guestReset was treated as the source attribute")
	}
	if hostdevsWithInvalidGuestReset(`<domain><devices><redirdev type="tcp"><source guestReset="" mode="connect" host="127.0.0.1" service="4000"/></redirdev></devices></domain>`) != nil {
		t.Fatal("redirection source was marked as a host device")
	}
	if hostdevsWithInvalidGuestReset("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithInvalidGuestReset("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevGuestReset(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevGuestResets": []missingHostdevGuestReset{{Type: "usb"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevguestreset", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备来宾复位", "guestReset", "不改设备", "data-tip", "没有写明直通设备启动策略", "usb"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevguestreset", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 guestReset") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备来宾复位已写成 off、uninitialized 或 on，没有填写 guestReset，没有 USB 直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
