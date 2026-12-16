package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidDisplay(t *testing.T) {
	if hostdevsWithInvalidDisplay(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	if hostdevsWithInvalidDisplay(`<domain><devices><hostdev mode="subsystem" type="pci" managed="yes"><source><address domain="0x0000" bus="0x00" slot="0x02" function="0x0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted display was marked")
	}
	for _, value := range []string{"on", "off", "ON", "Off"} {
		if hostdevsWithInvalidDisplay(`<domain><devices><hostdev type="pci" display="`+value+`"><source><address domain="0x0000" bus="0x00" slot="0x02" function="0x0"/></source></hostdev></devices></domain>`) != nil {
			t.Fatalf("usable display %q was marked", value)
		}
	}
	blank := hostdevsWithInvalidDisplay(`<domain><devices><hostdev type="pci" display=""><source><address domain="0x0000" bus="0x00" slot="0x02" function="0x0"/></source></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "pci" {
		t.Fatalf("blank display = %+v", blank)
	}
	if hostdevsWithInvalidDisplay(`<domain><devices><hostdev type="PCI" display=" on "><source><address domain="0x0000" bus="0x00" slot="0x02" function="0x0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("trimmed display was marked")
	}
	spaces := hostdevsWithInvalidDisplay(`<domain><devices><hostdev type="pci" display="  "></hostdev></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "pci" {
		t.Fatalf("space-only display = %+v", spaces)
	}
	maybe := hostdevsWithInvalidDisplay(`<domain><devices><hostdev type="pci" display="maybe"></hostdev></devices></domain>`)
	if len(maybe) != 1 || maybe[0].Type != "pci" {
		t.Fatalf("unknown display = %+v", maybe)
	}
	mixed := hostdevsWithInvalidDisplay(`<domain><devices><hostdev type="pci" display="on"></hostdev><hostdev type="pci" display=""></hostdev><hostdev type="pci"></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "pci" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithInvalidDisplay(`<domain><devices><hostdev type="usb" display=""><source><vendor id="0x1234"/><product id="0x5678"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("usb display was marked")
	}
	if hostdevsWithInvalidDisplay(`<domain><devices><hostdev type="mdev" model="vfio-pci" display=""><source><address uuid="12345678-1234-1234-1234-123456789abc"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("mediated display was marked")
	}
	if hostdevsWithInvalidDisplay(`<domain><devices><hostdev type="pci"><source display=""><address domain="0x0000" bus="0x00" slot="0x02" function="0x0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("nested display was treated as the host device attribute")
	}
	if hostdevsWithInvalidDisplay(`<domain><devices><graphics type="vnc" display=""/></devices></domain>`) != nil {
		t.Fatal("graphics display was marked")
	}
	if hostdevsWithInvalidDisplay(`<domain><devices><hostdev type="pci" ramfb=""></hostdev></devices></domain>`) != nil {
		t.Fatal("framebuffer was treated as the display switch")
	}
	if hostdevsWithInvalidDisplay("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithInvalidDisplay("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevDisplay(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevDisplays": []missingHostdevDisplay{{Type: "pci"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevdisplay", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备显示", "display", "不改设备", "data-tip", "没有写明直通设备帧缓冲", "pci"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevdisplay", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 display") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备显示已写成 on 或 off，没有填写 display，没有 PCI 直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
