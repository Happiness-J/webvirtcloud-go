package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidSCSISourceUnit(t *testing.T) {
	if hostdevsWithInvalidSCSISourceUnit(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	if hostdevsWithInvalidSCSISourceUnit(`<domain><devices><hostdev mode="subsystem" type="scsi" managed="no"><source protocol="adapter"><adapter type="scsi_host" name="scsi_host0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("source without an address was marked")
	}
	if hostdevsWithInvalidSCSISourceUnit(`<domain><devices><hostdev type="scsi"><source><address bus="0" target="0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted unit was marked")
	}
	for _, value := range []string{"0", "9", "00", "15", "255", "18446744073709551615", " 7 ", " 42 "} {
		xml := `<domain><devices><hostdev type="scsi"><source><address bus="0" target="0" unit="` + value + `"/></source></hostdev></devices></domain>`
		if hostdevsWithInvalidSCSISourceUnit(xml) != nil {
			t.Fatalf("usable unit %q was marked", value)
		}
	}
	blank := hostdevsWithInvalidSCSISourceUnit(`<domain><devices><hostdev type="scsi"><source><address bus="0" target="0" unit=""/></source></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "scsi" {
		t.Fatalf("blank unit = %+v", blank)
	}
	spaces := hostdevsWithInvalidSCSISourceUnit(`<domain><devices><hostdev type=" SCSI "><source><address bus="0" target="0" unit="   "/></source></hostdev></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "SCSI" {
		t.Fatalf("spaces = %+v", spaces)
	}
	twentyOne := hostdevsWithInvalidSCSISourceUnit(`<domain><devices><hostdev type="scsi"><source><address bus="0" target="0" unit="100000000000000000000"/></source></hostdev></devices></domain>`)
	if len(twentyOne) != 1 || twentyOne[0].Type != "scsi" {
		t.Fatalf("twenty one digits = %+v", twentyOne)
	}
	hex := hostdevsWithInvalidSCSISourceUnit(`<domain><devices><hostdev type="scsi"><source><address bus="0" target="0" unit="0x1"/></source></hostdev></devices></domain>`)
	if len(hex) != 1 || hex[0].Type != "scsi" {
		t.Fatalf("hex = %+v", hex)
	}
	signed := hostdevsWithInvalidSCSISourceUnit(`<domain><devices><hostdev type="scsi"><source><address bus="0" target="0" unit="+1"/></source></hostdev></devices></domain>`)
	if len(signed) != 1 || signed[0].Type != "scsi" {
		t.Fatalf("signed = %+v", signed)
	}
	mixed := hostdevsWithInvalidSCSISourceUnit(`<domain><devices><hostdev type="scsi"><source><address bus="0" target="0" unit="0"/></source></hostdev><hostdev type="scsi"><source><address bus="0" target="0" unit=""/></source></hostdev><hostdev type="scsi"><source><address bus="0" target="0"/></source></hostdev><hostdev type="scsi"><source><address bus="15" target="1" unit="2"/></source></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "scsi" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithInvalidSCSISourceUnit(`<domain><devices><hostdev type="pci"><source><address unit="100"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("pci source unit was marked")
	}
	if hostdevsWithInvalidSCSISourceUnit(`<domain><devices><hostdev type="scsi_host"><source><address unit="100"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("scsi_host device was marked")
	}
	if hostdevsWithInvalidSCSISourceUnit(`<domain><devices><hostdev type="scsi" unit="100"><source protocol="adapter"><address bus="0" target="0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("hostdev attribute was treated as the source unit")
	}
	if hostdevsWithInvalidSCSISourceUnit(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:lun0"><address bus="0" target="0" unit="0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("usable source unit was marked because of protocol or name")
	}
	if hostdevsWithInvalidSCSISourceUnit(`<domain><devices><hostdev type="scsi"><source><adapter type="scsi_host" name="scsi_host0"/><address bus="0" target="0" unit="bad"/></source></hostdev></devices></domain>`) == nil {
		t.Fatal("adapter was treated as the source unit")
	}
	if hostdevsWithInvalidSCSISourceUnit(`<domain><devices><hostdev type="scsi"><source><address bus="bad" target="bad" unit="0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("usable source unit was marked because of the source bus or target")
	}
	if hostdevsWithInvalidSCSISourceUnit(`<domain><devices><hostdev type="scsi"><address unit="100" type="drive"/></hostdev></devices></domain>`) != nil {
		t.Fatal("guest address unit was marked as the source unit")
	}
	if hostdevsWithInvalidSCSISourceUnit(`<domain><devices><disk device="lun"><source><address bus="0" target="0" unit="100"/></source><target dev="sdb" bus="scsi"/></disk></devices></domain>`) != nil {
		t.Fatal("disk source unit was marked as a host device")
	}
	if hostdevsWithInvalidSCSISourceUnit("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithInvalidSCSISourceUnit("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevSCSISourceUnit(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevSCSISourceUnit": []missingHostdevSCSISourceUnit{{Type: "scsi"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevscsisourceunit", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备 SCSI 源单元", "source address", "unit", "1 到 20 位十进制", "不改设备", "data-tip", "没有写明直通设备 SCSI 源目标", "scsi"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevscsisourceunit", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 source address 的 unit") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备 SCSI 源单元已写成 1 到 20 位十进制，没有填写 unit，不是 SCSI 直通，没有直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
