package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidBootOrder(t *testing.T) {
	if hostdevsWithInvalidBootOrder(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	if hostdevsWithInvalidBootOrder(`<domain><devices><hostdev mode="subsystem" type="pci" managed="yes"><source><address domain="0x0000" bus="0x00" slot="0x02" function="0x0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted boot element was marked")
	}
	if hostdevsWithInvalidBootOrder(`<domain><devices><hostdev type="pci"><boot order="1"/></hostdev></devices></domain>`) != nil {
		t.Fatal("positive boot order was marked")
	}
	empty := hostdevsWithInvalidBootOrder(`<domain><devices><hostdev type="usb"><boot order=""/></hostdev></devices></domain>`)
	if len(empty) != 1 || empty[0].Type != "usb" {
		t.Fatalf("empty order = %+v", empty)
	}
	blank := hostdevsWithInvalidBootOrder(`<domain><devices><hostdev type="  scsi  "><boot order="  "/></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "scsi" {
		t.Fatalf("blank order = %+v", blank)
	}
	for _, value := range []string{"0", "01", "first", "-1", " 2 ", "+3"} {
		got := hostdevsWithInvalidBootOrder(`<domain><devices><hostdev type="pci"><boot order="` + value + `"/></hostdev></devices></domain>`)
		if len(got) != 1 || got[0].Type != "pci" {
			t.Fatalf("invalid order %q = %+v", value, got)
		}
	}
	untyped := hostdevsWithInvalidBootOrder(`<domain><devices><hostdev><boot order=""/></hostdev></devices></domain>`)
	if len(untyped) != 1 || untyped[0].Type != "" {
		t.Fatalf("untyped = %+v", untyped)
	}
	mixed := hostdevsWithInvalidBootOrder(`<domain><devices><hostdev type="pci"><boot order="2"/></hostdev><hostdev type="usb"></hostdev><hostdev type="scsi" startupPolicy="mandatory"><boot order="no"/></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "scsi" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithInvalidBootOrder(`<domain><devices><hostdev type="pci"></hostdev><filesystem type="mount"><target dir="share"/><boot order=""/></filesystem></devices></domain>`) != nil {
		t.Fatal("a filesystem boot order was treated as a host device")
	}
	if hostdevsWithInvalidBootOrder(`<domain><hostdev type="pci"><boot order=""/></hostdev></domain>`) != nil {
		t.Fatal("host device outside devices was marked")
	}
	if hostdevsWithInvalidBootOrder("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithInvalidBootOrder("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevBootOrder(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevBootOrders": []missingHostdevBootOrder{{Type: "pci"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevbootorder", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备启动顺序", "boot", "order", "正整数", "不改设备", "data-tip", "没有写明直通设备启动策略", "pci", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevbootorder", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 boot") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备启动顺序已是正整数，没有填写 boot，没有直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
