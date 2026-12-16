package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidSCSISourceBus(t *testing.T) {
	if hostdevsWithInvalidSCSISourceBus(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	if hostdevsWithInvalidSCSISourceBus(`<domain><devices><hostdev mode="subsystem" type="scsi" managed="no"><source protocol="adapter"><adapter type="scsi_host" name="scsi_host0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("source without an address was marked")
	}
	if hostdevsWithInvalidSCSISourceBus(`<domain><devices><hostdev type="scsi"><source><address target="0" unit="0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted bus was marked")
	}
	for _, value := range []string{"0", "9", "00", "15", "99", " 7 ", " 42 "} {
		xml := `<domain><devices><hostdev type="scsi"><source><address bus="` + value + `" target="0" unit="0"/></source></hostdev></devices></domain>`
		if hostdevsWithInvalidSCSISourceBus(xml) != nil {
			t.Fatalf("usable bus %q was marked", value)
		}
	}
	blank := hostdevsWithInvalidSCSISourceBus(`<domain><devices><hostdev type="scsi"><source><address bus="" target="0" unit="0"/></source></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "scsi" {
		t.Fatalf("blank bus = %+v", blank)
	}
	spaces := hostdevsWithInvalidSCSISourceBus(`<domain><devices><hostdev type=" SCSI "><source><address bus="   " target="0" unit="0"/></source></hostdev></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "SCSI" {
		t.Fatalf("spaces = %+v", spaces)
	}
	three := hostdevsWithInvalidSCSISourceBus(`<domain><devices><hostdev type="scsi"><source><address bus="100" target="0" unit="0"/></source></hostdev></devices></domain>`)
	if len(three) != 1 || three[0].Type != "scsi" {
		t.Fatalf("three digits = %+v", three)
	}
	hex := hostdevsWithInvalidSCSISourceBus(`<domain><devices><hostdev type="scsi"><source><address bus="0x1" target="0" unit="0"/></source></hostdev></devices></domain>`)
	if len(hex) != 1 || hex[0].Type != "scsi" {
		t.Fatalf("hex = %+v", hex)
	}
	signed := hostdevsWithInvalidSCSISourceBus(`<domain><devices><hostdev type="scsi"><source><address bus="+1" target="0" unit="0"/></source></hostdev></devices></domain>`)
	if len(signed) != 1 || signed[0].Type != "scsi" {
		t.Fatalf("signed = %+v", signed)
	}
	mixed := hostdevsWithInvalidSCSISourceBus(`<domain><devices><hostdev type="scsi"><source><address bus="0" target="0" unit="0"/></source></hostdev><hostdev type="scsi"><source><address bus="" target="0" unit="0"/></source></hostdev><hostdev type="scsi"><source><address target="0" unit="0"/></source></hostdev><hostdev type="scsi"><source><address bus="15" target="1" unit="0"/></source></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "scsi" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithInvalidSCSISourceBus(`<domain><devices><hostdev type="pci"><source><address bus="100"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("pci source bus was marked")
	}
	if hostdevsWithInvalidSCSISourceBus(`<domain><devices><hostdev type="scsi_host"><source><address bus="100"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("scsi_host device was marked")
	}
	if hostdevsWithInvalidSCSISourceBus(`<domain><devices><hostdev type="scsi" bus="100"><source protocol="adapter"><address target="0" unit="0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("hostdev attribute was treated as the source bus")
	}
	if hostdevsWithInvalidSCSISourceBus(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:lun0"><address bus="0" target="0" unit="0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("usable source bus was marked because of protocol or name")
	}
	if hostdevsWithInvalidSCSISourceBus(`<domain><devices><hostdev type="scsi"><source><adapter type="scsi_host" name="scsi_host0"/><address bus="bad" target="0" unit="0"/></source></hostdev></devices></domain>`) == nil {
		t.Fatal("adapter was treated as the source bus")
	}
	if hostdevsWithInvalidSCSISourceBus(`<domain><devices><hostdev type="scsi"><address bus="100" type="drive"/></hostdev></devices></domain>`) != nil {
		t.Fatal("guest address bus was marked as the source bus")
	}
	if hostdevsWithInvalidSCSISourceBus(`<domain><devices><disk device="lun"><source><address bus="100" target="0" unit="0"/></source><target dev="sdb" bus="scsi"/></disk></devices></domain>`) != nil {
		t.Fatal("disk source bus was marked as a host device")
	}
	if hostdevsWithInvalidSCSISourceBus("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithInvalidSCSISourceBus("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevSCSISourceBus(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevSCSISourceBus": []missingHostdevSCSISourceBus{{Type: "scsi"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevscsisourcebus", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备 SCSI 源总线", "source address", "bus", "1 到 2 位十进制", "不改设备", "data-tip", "没有写明直通设备 SCSI 适配器", "scsi"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevscsisourcebus", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 source address 的 bus") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备 SCSI 源总线已写成 1 到 2 位十进制，没有填写 bus，不是 SCSI 直通，没有直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
