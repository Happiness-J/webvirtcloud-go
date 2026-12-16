package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidSCSIProtocol(t *testing.T) {
	if hostdevsWithInvalidSCSIProtocol(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	if hostdevsWithInvalidSCSIProtocol(`<domain><devices><hostdev mode="subsystem" type="scsi" managed="no"><source><adapter name="scsi_host0"/><address bus="0" target="0" unit="0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted protocol was marked")
	}
	for _, value := range []string{"adapter", "iscsi", "ADAPTER", "iSCSI"} {
		if hostdevsWithInvalidSCSIProtocol(`<domain><devices><hostdev type="scsi"><source protocol="`+value+`"><adapter name="scsi_host0"/><address bus="0" target="0" unit="0"/></source></hostdev></devices></domain>`) != nil {
			t.Fatalf("usable protocol %q was marked", value)
		}
	}
	blank := hostdevsWithInvalidSCSIProtocol(`<domain><devices><hostdev type="scsi"><source protocol=""><adapter name="scsi_host0"/></source></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "scsi" {
		t.Fatalf("blank protocol = %+v", blank)
	}
	if hostdevsWithInvalidSCSIProtocol(`<domain><devices><hostdev type="SCSI"><source protocol=" adapter "><adapter name="scsi_host0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("trimmed protocol was marked")
	}
	spaces := hostdevsWithInvalidSCSIProtocol(`<domain><devices><hostdev type="scsi"><source protocol="  "></source></hostdev></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "scsi" {
		t.Fatalf("space-only protocol = %+v", spaces)
	}
	maybe := hostdevsWithInvalidSCSIProtocol(`<domain><devices><hostdev type="scsi"><source protocol="rbd"></source></hostdev></devices></domain>`)
	if len(maybe) != 1 || maybe[0].Type != "scsi" {
		t.Fatalf("unknown protocol = %+v", maybe)
	}
	mixed := hostdevsWithInvalidSCSIProtocol(`<domain><devices><hostdev type="scsi"><source protocol="adapter"></source></hostdev><hostdev type="scsi"><source protocol=""></source></hostdev><hostdev type="scsi"><source></source></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "scsi" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithInvalidSCSIProtocol(`<domain><devices><hostdev type="pci"><source protocol="rbd"><address domain="0x0000" bus="0x00" slot="0x02" function="0x0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("pci protocol was marked")
	}
	if hostdevsWithInvalidSCSIProtocol(`<domain><devices><hostdev type="scsi_host"><source protocol="vhost" wwpn="naa.5000000000000001"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("scsi_host protocol was marked")
	}
	if hostdevsWithInvalidSCSIProtocol(`<domain><devices><hostdev type="scsi" protocol="rbd"><source><adapter name="scsi_host0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("hostdev protocol was treated as the source attribute")
	}
	if hostdevsWithInvalidSCSIProtocol(`<domain><devices><hostdev type="scsi"><source><adapter name="scsi_host0"/><host protocol="rbd" name="portal"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("nested protocol was treated as the source attribute")
	}
	if hostdevsWithInvalidSCSIProtocol(`<domain><devices><disk device="lun"><source protocol="rbd" name="pool/image"/><target dev="sdb" bus="scsi"/></disk></devices></domain>`) != nil {
		t.Fatal("disk protocol was marked as a host device")
	}
	if hostdevsWithInvalidSCSIProtocol(`<domain><devices><hostdev type="scsi" rawio="yes"><source><adapter name="scsi_host0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("rawio was treated as protocol")
	}
	if hostdevsWithInvalidSCSIProtocol("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithInvalidSCSIProtocol("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevSCSIProtocol(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevSCSIProtocol": []missingHostdevSCSIProtocol{{Type: "scsi"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevscsiprotocol", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备 SCSI 源协议", "protocol", "adapter", "iscsi", "不改设备", "data-tip", "没有写明直通设备原始 IO", "scsi", "不显示协议"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevscsiprotocol", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 source protocol") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备 SCSI 源协议已写成 adapter 或 iscsi，没有填写 protocol，不是 SCSI 直通，没有直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
