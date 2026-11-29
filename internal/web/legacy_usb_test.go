package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestLegacyUSBControllersKeepOnlyICH9Split(t *testing.T) {
	xmlText := `<domain><devices>
		<controller type="usb" index="0" model="ich9-ehci1"/>
		<controller type="usb" index="0" model="ich9-uhci1"/>
		<controller type="usb" index="0" model="ich9-uhci2"/>
		<controller type="usb" index="0" model="ICH9-UHCI3"/>
		<controller type="usb" index="1" model="qemu-xhci"/>
		<controller type="usb" index="2" model="piix3-uhci1"/>
		<controller type="pci" index="0" model="ich9-ehci1"/>
		<controller type="usb" index="3" model=""/>
	</devices></domain>`
	got := legacyUSBControllers(xmlText)
	if len(got) != 4 || got[0].Model != "ich9-ehci1" || got[1].Model != "ich9-uhci1" || got[3].Model != "ich9-uhci3" || got[0].Index != "0" {
		t.Fatalf("controllers = %+v", got)
	}
	if legacyUSBControllers(`<domain><devices><controller type="usb" model="qemu-xhci"/></devices></domain>`) != nil {
		t.Fatal("qemu-xhci was listed")
	}
	if legacyUSBControllers(`<domain><devices><controller type="usb" model="piix3-uhci1"/></devices></domain>`) != nil {
		t.Fatal("piix3-uhci was listed")
	}
	if legacyUSBControllers(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("a domain without USB controllers was listed")
	}
	if legacyUSBControllers("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if legacyUSBControllers("  ") != nil {
		t.Fatal("blank XML was listed")
	}
}

func TestVMDetailRendersLegacyUSB(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"LegacyUSB": []legacyUSBController{{Model: "ich9-ehci1", Index: "0"}, {Model: "ich9-uhci1", Index: "0"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "legacyusb", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"USB 控制器仍是老式分控", "ich9-ehci1", "ich9-uhci1", "不改控制器", "xHCI"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "legacyusb", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "没有仍使用 ich9-ehci 或 ich9-uhci 的 USB 控制器") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
