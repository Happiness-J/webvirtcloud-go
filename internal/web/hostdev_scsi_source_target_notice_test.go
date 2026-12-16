package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidSCSISourceTarget(t *testing.T) {
	if hostdevsWithInvalidSCSISourceTarget(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	if hostdevsWithInvalidSCSISourceTarget(`<domain><devices><hostdev mode="subsystem" type="scsi" managed="no"><source protocol="adapter"><adapter type="scsi_host" name="scsi_host0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("source without an address was marked")
	}
	if hostdevsWithInvalidSCSISourceTarget(`<domain><devices><hostdev type="scsi"><source><address bus="0" unit="0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted target was marked")
	}
	for _, value := range []string{"0", "9", "00", "15", "255", "4294967295", " 7 ", " 42 "} {
		xml := `<domain><devices><hostdev type="scsi"><source><address bus="0" target="` + value + `" unit="0"/></source></hostdev></devices></domain>`
		if hostdevsWithInvalidSCSISourceTarget(xml) != nil {
			t.Fatalf("usable target %q was marked", value)
		}
	}
	blank := hostdevsWithInvalidSCSISourceTarget(`<domain><devices><hostdev type="scsi"><source><address bus="0" target="" unit="0"/></source></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "scsi" {
		t.Fatalf("blank target = %+v", blank)
	}
	spaces := hostdevsWithInvalidSCSISourceTarget(`<domain><devices><hostdev type=" SCSI "><source><address bus="0" target="   " unit="0"/></source></hostdev></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "SCSI" {
		t.Fatalf("spaces = %+v", spaces)
	}
	eleven := hostdevsWithInvalidSCSISourceTarget(`<domain><devices><hostdev type="scsi"><source><address bus="0" target="10000000000" unit="0"/></source></hostdev></devices></domain>`)
	if len(eleven) != 1 || eleven[0].Type != "scsi" {
		t.Fatalf("eleven digits = %+v", eleven)
	}
	hex := hostdevsWithInvalidSCSISourceTarget(`<domain><devices><hostdev type="scsi"><source><address bus="0" target="0x1" unit="0"/></source></hostdev></devices></domain>`)
	if len(hex) != 1 || hex[0].Type != "scsi" {
		t.Fatalf("hex = %+v", hex)
	}
	signed := hostdevsWithInvalidSCSISourceTarget(`<domain><devices><hostdev type="scsi"><source><address bus="0" target="+1" unit="0"/></source></hostdev></devices></domain>`)
	if len(signed) != 1 || signed[0].Type != "scsi" {
		t.Fatalf("signed = %+v", signed)
	}
	mixed := hostdevsWithInvalidSCSISourceTarget(`<domain><devices><hostdev type="scsi"><source><address bus="0" target="0" unit="0"/></source></hostdev><hostdev type="scsi"><source><address bus="0" target="" unit="0"/></source></hostdev><hostdev type="scsi"><source><address bus="0" unit="0"/></source></hostdev><hostdev type="scsi"><source><address bus="15" target="1" unit="0"/></source></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "scsi" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithInvalidSCSISourceTarget(`<domain><devices><hostdev type="pci"><source><address target="100"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("pci source target was marked")
	}
	if hostdevsWithInvalidSCSISourceTarget(`<domain><devices><hostdev type="scsi_host"><source><address target="100"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("scsi_host device was marked")
	}
	if hostdevsWithInvalidSCSISourceTarget(`<domain><devices><hostdev type="scsi" target="100"><source protocol="adapter"><address bus="0" unit="0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("hostdev attribute was treated as the source target")
	}
	if hostdevsWithInvalidSCSISourceTarget(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:lun0"><address bus="0" target="0" unit="0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("usable source target was marked because of protocol or name")
	}
	if hostdevsWithInvalidSCSISourceTarget(`<domain><devices><hostdev type="scsi"><source><adapter type="scsi_host" name="scsi_host0"/><address bus="0" target="bad" unit="0"/></source></hostdev></devices></domain>`) == nil {
		t.Fatal("adapter was treated as the source target")
	}
	if hostdevsWithInvalidSCSISourceTarget(`<domain><devices><hostdev type="scsi"><source><address bus="bad" target="0" unit="0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("usable source target was marked because of the source bus")
	}
	if hostdevsWithInvalidSCSISourceTarget(`<domain><devices><hostdev type="scsi"><address target="100" type="drive"/></hostdev></devices></domain>`) != nil {
		t.Fatal("guest address target was marked as the source target")
	}
	if hostdevsWithInvalidSCSISourceTarget(`<domain><devices><disk device="lun"><source><address bus="0" target="100" unit="0"/></source><target dev="sdb" bus="scsi"/></disk></devices></domain>`) != nil {
		t.Fatal("disk source target was marked as a host device")
	}
	if hostdevsWithInvalidSCSISourceTarget("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithInvalidSCSISourceTarget("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevSCSISourceTarget(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevSCSISourceTarget": []missingHostdevSCSISourceTarget{{Type: "scsi"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevscsisourcetarget", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备 SCSI 源目标", "source address", "target", "1 到 10 位十进制", "不改设备", "data-tip", "没有写明直通设备 SCSI 源总线", "scsi"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevscsisourcetarget", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 source address 的 target") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备 SCSI 源目标已写成 1 到 10 位十进制，没有填写 target，不是 SCSI 直通，没有直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
