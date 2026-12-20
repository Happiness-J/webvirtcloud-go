package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidWriteFiltering(t *testing.T) {
	if hostdevsWithInvalidWriteFiltering(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	if hostdevsWithInvalidWriteFiltering(`<domain><devices><hostdev mode="subsystem" type="pci" managed="yes"><source><address domain="0x0000" bus="0x00" slot="0x02" function="0x0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted writeFiltering was marked")
	}
	for _, value := range []string{"yes", "no", "YES", "No"} {
		if hostdevsWithInvalidWriteFiltering(`<domain><devices><hostdev type="pci"><source writeFiltering="`+value+`"><address domain="0x0000" bus="0x00" slot="0x02" function="0x0"/></source></hostdev></devices></domain>`) != nil {
			t.Fatalf("usable writeFiltering %q was marked", value)
		}
	}
	blank := hostdevsWithInvalidWriteFiltering(`<domain><devices><hostdev type="pci"><source writeFiltering=""><address domain="0x0000" bus="0x00" slot="0x02" function="0x0"/></source></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "pci" {
		t.Fatalf("blank writeFiltering = %+v", blank)
	}
	if hostdevsWithInvalidWriteFiltering(`<domain><devices><hostdev type="PCI"><source writeFiltering=" yes "><address domain="0x0000" bus="0x00" slot="0x02" function="0x0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("trimmed writeFiltering was marked")
	}
	spaces := hostdevsWithInvalidWriteFiltering(`<domain><devices><hostdev type="pci"><source writeFiltering="  "></source></hostdev></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "pci" {
		t.Fatalf("space-only writeFiltering = %+v", spaces)
	}
	maybe := hostdevsWithInvalidWriteFiltering(`<domain><devices><hostdev type="pci"><source writeFiltering="maybe"></source></hostdev></devices></domain>`)
	if len(maybe) != 1 || maybe[0].Type != "pci" {
		t.Fatalf("unknown writeFiltering = %+v", maybe)
	}
	mixed := hostdevsWithInvalidWriteFiltering(`<domain><devices><hostdev type="pci"><source writeFiltering="yes"></source></hostdev><hostdev type="pci"><source writeFiltering=""></source></hostdev><hostdev type="pci"><source></source></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "pci" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithInvalidWriteFiltering(`<domain><devices><hostdev type="usb" startupPolicy="optional"><source writeFiltering="" guestReset="on"><vendor id="0x1234"/><product id="0x5678"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("usb source writeFiltering was marked")
	}
	if hostdevsWithInvalidWriteFiltering(`<domain><devices><hostdev type="pci"><source><address writeFiltering="" domain="0x0000" bus="0x00" slot="0x02" function="0x0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("nested writeFiltering was treated as the source attribute")
	}
	if hostdevsWithInvalidWriteFiltering(`<domain><devices><redirdev type="tcp"><source writeFiltering="" mode="connect" host="127.0.0.1" service="4000"/></redirdev></devices></domain>`) != nil {
		t.Fatal("redirection source writeFiltering was marked")
	}
	if hostdevsWithInvalidWriteFiltering("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithInvalidWriteFiltering("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevWriteFiltering(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevWriteFilterings": []missingHostdevWriteFiltering{{Type: "pci"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevwritefiltering", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备写过滤", "writeFiltering", "不改设备", "data-tip", "没有写明直通设备来宾复位", "pci"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevwritefiltering", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 writeFiltering") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备写过滤已写成 yes 或 no，没有填写 writeFiltering，没有 PCI 直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
