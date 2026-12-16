package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithBlankSCSISourceName(t *testing.T) {
	if hostdevsWithBlankSCSISourceName(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	if hostdevsWithBlankSCSISourceName(`<domain><devices><hostdev mode="subsystem" type="scsi" managed="no"><source protocol="iscsi"><host name="portal.example" port="3260"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted name was marked")
	}
	if hostdevsWithBlankSCSISourceName(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example" port="3260"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("filled name was marked")
	}
	if hostdevsWithBlankSCSISourceName(`<domain><devices><hostdev type="SCSI"><source protocol=" iSCSI " name=" iqn.example:lun0 "></source></hostdev></devices></domain>`) != nil {
		t.Fatal("trimmed name was marked")
	}
	blank := hostdevsWithBlankSCSISourceName(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name=""><host name="portal.example" port="3260"/></source></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "scsi" {
		t.Fatalf("blank name = %+v", blank)
	}
	spaces := hostdevsWithBlankSCSISourceName(`<domain><devices><hostdev type="scsi"><source protocol="ISCSI" name="  "></source></hostdev></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "scsi" {
		t.Fatalf("space-only name = %+v", spaces)
	}
	if hostdevsWithBlankSCSISourceName(`<domain><devices><hostdev type="scsi"><source protocol="adapter" name=""><adapter name="scsi_host0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("adapter source was marked")
	}
	if hostdevsWithBlankSCSISourceName(`<domain><devices><hostdev type="scsi"><source name=""></source></hostdev></devices></domain>`) != nil {
		t.Fatal("source without protocol was marked")
	}
	if hostdevsWithBlankSCSISourceName(`<domain><devices><hostdev type="scsi"><source protocol="rbd" name=""></source></hostdev></devices></domain>`) != nil {
		t.Fatal("non-iscsi protocol was marked")
	}
	mixed := hostdevsWithBlankSCSISourceName(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:ok"></source></hostdev><hostdev type="scsi"><source protocol="iscsi" name=""></source></hostdev><hostdev type="scsi"><source protocol="iscsi"></source></hostdev><hostdev type="scsi"><source protocol="adapter" name=""></source></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "scsi" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithBlankSCSISourceName(`<domain><devices><hostdev type="pci"><source protocol="iscsi" name=""><address domain="0x0000" bus="0x00" slot="0x02" function="0x0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("pci name was marked")
	}
	if hostdevsWithBlankSCSISourceName(`<domain><devices><hostdev type="scsi_host"><source protocol="iscsi" name="" wwpn="naa.5000000000000001"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("scsi_host name was marked")
	}
	if hostdevsWithBlankSCSISourceName(`<domain><devices><hostdev type="scsi" name=""><source protocol="iscsi" name="iqn.example:lun0"></source></hostdev></devices></domain>`) != nil {
		t.Fatal("hostdev name was treated as the source attribute")
	}
	if hostdevsWithBlankSCSISourceName(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:lun0"><host name="" port="3260"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("nested name was treated as the source attribute")
	}
	if hostdevsWithBlankSCSISourceName(`<domain><devices><disk device="lun"><source protocol="iscsi" name=""/><target dev="sdb" bus="scsi"/></disk></devices></domain>`) != nil {
		t.Fatal("disk name was marked as a host device")
	}
	if hostdevsWithBlankSCSISourceName(`<domain><devices><hostdev type="scsi" rawio="yes"><source protocol="iscsi" name="iqn.example:lun0"></source></hostdev></devices></domain>`) != nil {
		t.Fatal("rawio was treated as the source name")
	}
	if hostdevsWithBlankSCSISourceName(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:lun0"></source></hostdev></devices></domain>`) != nil {
		t.Fatal("a known protocol was treated as the source name")
	}
	if hostdevsWithBlankSCSISourceName("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithBlankSCSISourceName("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevSCSISourceName(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevSCSISourceName": []missingHostdevSCSISourceName{{Type: "scsi"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevscsisourcename", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备 SCSI 源名称", "name", "iscsi", "不改设备", "data-tip", "没有写明直通设备 SCSI 源协议", "scsi", "不显示名称"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "iqn.") {
		t.Fatal("rendered notice displayed a source name")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevscsisourcename", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 source name") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备 SCSI 源名称已填写，没有填写 name，不是 iSCSI 源，不是 SCSI 直通，没有直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
