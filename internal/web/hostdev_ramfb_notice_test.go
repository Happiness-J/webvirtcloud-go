package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidRAMFB(t *testing.T) {
	if hostdevsWithInvalidRAMFB(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	if hostdevsWithInvalidRAMFB(`<domain><devices><hostdev mode="subsystem" type="pci" managed="yes"><source><address domain="0x0000" bus="0x00" slot="0x02" function="0x0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted ramfb was marked")
	}
	for _, value := range []string{"on", "off", "ON", "Off"} {
		if hostdevsWithInvalidRAMFB(`<domain><devices><hostdev type="pci" ramfb="`+value+`"><source><address domain="0x0000" bus="0x00" slot="0x02" function="0x0"/></source></hostdev></devices></domain>`) != nil {
			t.Fatalf("usable ramfb %q was marked", value)
		}
	}
	blank := hostdevsWithInvalidRAMFB(`<domain><devices><hostdev type="pci" ramfb=""><source><address domain="0x0000" bus="0x00" slot="0x02" function="0x0"/></source></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "pci" {
		t.Fatalf("blank ramfb = %+v", blank)
	}
	if hostdevsWithInvalidRAMFB(`<domain><devices><hostdev type="PCI" ramfb=" on "><source><address domain="0x0000" bus="0x00" slot="0x02" function="0x0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("trimmed ramfb was marked")
	}
	spaces := hostdevsWithInvalidRAMFB(`<domain><devices><hostdev type="pci" ramfb="  "></hostdev></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "pci" {
		t.Fatalf("space-only ramfb = %+v", spaces)
	}
	maybe := hostdevsWithInvalidRAMFB(`<domain><devices><hostdev type="pci" ramfb="maybe"></hostdev></devices></domain>`)
	if len(maybe) != 1 || maybe[0].Type != "pci" {
		t.Fatalf("unknown ramfb = %+v", maybe)
	}
	mixed := hostdevsWithInvalidRAMFB(`<domain><devices><hostdev type="pci" ramfb="on"></hostdev><hostdev type="pci" ramfb=""></hostdev><hostdev type="pci"></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "pci" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithInvalidRAMFB(`<domain><devices><hostdev type="usb" ramfb=""><source><vendor id="0x1234"/><product id="0x5678"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("usb ramfb was marked")
	}
	if hostdevsWithInvalidRAMFB(`<domain><devices><hostdev type="mdev" model="vfio-pci" ramfb=""><source><address uuid="12345678-1234-1234-1234-123456789abc"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("mediated ramfb was marked")
	}
	if hostdevsWithInvalidRAMFB(`<domain><devices><hostdev type="pci"><source ramfb=""><address domain="0x0000" bus="0x00" slot="0x02" function="0x0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("nested ramfb was treated as the host device attribute")
	}
	if hostdevsWithInvalidRAMFB(`<domain><devices><video><model type="ramfb"/></video></devices></domain>`) != nil {
		t.Fatal("video model ramfb was marked")
	}
	if hostdevsWithInvalidRAMFB("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithInvalidRAMFB("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevRAMFB(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevRAMFBs": []missingHostdevRAMFB{{Type: "pci"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevramfb", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备帧缓冲", "ramfb", "不改设备", "data-tip", "没有写明直通设备启动映像", "pci"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevramfb", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 ramfb") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备帧缓冲已写成 on 或 off，没有填写 ramfb，没有 PCI 直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
