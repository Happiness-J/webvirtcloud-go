package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidAddressType(t *testing.T) {
	if hostdevsWithInvalidAddressType(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	if hostdevsWithInvalidAddressType(`<domain><devices><hostdev mode="subsystem" type="pci" managed="yes"><source><address domain="0x0000" bus="0x00" slot="0x02" function="0x0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("source address without a guest address was marked")
	}
	for _, value := range []string{"pci", "drive", "virtio-serial", "ccid", "usb", "spapr-vio", "ccw", "isa", "virtio-mmio", "dimm", "unassigned"} {
		if hostdevsWithInvalidAddressType(`<domain><devices><hostdev type="pci"><address type="`+value+`"/></hostdev></devices></domain>`) != nil {
			t.Fatalf("known address type %q was marked", value)
		}
	}
	blank := hostdevsWithInvalidAddressType(`<domain><devices><hostdev type="usb"><address type=""/></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "usb" {
		t.Fatalf("blank address type = %+v", blank)
	}
	omitted := hostdevsWithInvalidAddressType(`<domain><devices><hostdev type="scsi"><address bus="0"/></hostdev></devices></domain>`)
	if len(omitted) != 1 || omitted[0].Type != "scsi" {
		t.Fatalf("omitted address type = %+v", omitted)
	}
	spaces := hostdevsWithInvalidAddressType(`<domain><devices><hostdev type="pci"><address type=" pci "/></hostdev></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "pci" {
		t.Fatalf("padded address type = %+v", spaces)
	}
	maybe := hostdevsWithInvalidAddressType(`<domain><devices><hostdev type="net"><address type="maybe"/></hostdev></devices></domain>`)
	if len(maybe) != 1 || maybe[0].Type != "net" {
		t.Fatalf("unknown address type = %+v", maybe)
	}
	mixed := hostdevsWithInvalidAddressType(`<domain><devices><hostdev type="pci"><address type="pci"/></hostdev><hostdev type="usb"><address type=""/></hostdev><hostdev type="scsi"></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "usb" {
		t.Fatalf("mixed = %+v", mixed)
	}
	untyped := hostdevsWithInvalidAddressType(`<domain><devices><hostdev><address type="maybe"/></hostdev></devices></domain>`)
	if len(untyped) != 1 || untyped[0].Type != "" {
		t.Fatalf("untyped host device = %+v", untyped)
	}
	if hostdevsWithInvalidAddressType(`<domain><devices><hostdev type="pci"><source><address type="maybe"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("source address type was treated as the guest address")
	}
	if hostdevsWithInvalidAddressType(`<domain><devices><hostdev type="pci"><address type="pci"><address type="maybe"/></address></hostdev></devices></domain>`) != nil {
		t.Fatal("nested address was marked")
	}
	if hostdevsWithInvalidAddressType(`<domain><devices><redirdev bus="usb" type="spicevmc"><address type="maybe"/></redirdev></devices></domain>`) != nil {
		t.Fatal("redirection address was marked")
	}
	if hostdevsWithInvalidAddressType(`<domain><devices><hostdev type="pci"></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted address element was marked")
	}
	if hostdevsWithInvalidAddressType(`<domain><devices><hostdev type="maybe"></hostdev></devices></domain>`) != nil {
		t.Fatal("device type was treated as the address type")
	}
	if hostdevsWithInvalidAddressType("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithInvalidAddressType("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevAddressType(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevAddressTypes": []missingHostdevAddressType{{Type: "pci"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevaddresstype", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备地址类型", "address", "不改设备", "data-tip", "没有写明直通设备类型", "pci", "不显示地址类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevaddresstype", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 address") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备地址类型已写明，没有填写 address，没有直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
