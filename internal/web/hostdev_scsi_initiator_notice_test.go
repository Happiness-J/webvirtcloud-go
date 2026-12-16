package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithBlankSCSIInitiator(t *testing.T) {
	if hostdevsWithBlankSCSIInitiator(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	if hostdevsWithBlankSCSIInitiator(`<domain><devices><hostdev mode="subsystem" type="scsi" managed="no"><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example" port="3260"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted initiator was marked")
	}
	if hostdevsWithBlankSCSIInitiator(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:lun0"><initiator><iqn/></initiator></source></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted iqn name was marked")
	}
	if hostdevsWithBlankSCSIInitiator(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:lun0"><initiator><iqn name="iqn.1994-05.com.example:client"/></initiator></source></hostdev></devices></domain>`) != nil {
		t.Fatal("filled initiator name was marked")
	}
	if hostdevsWithBlankSCSIInitiator(`<domain><devices><hostdev type="SCSI"><source protocol=" iSCSI " name="iqn.example:lun0"><initiator><iqn name=" iqn.1994-05.com.example:client "/></initiator></source></hostdev></devices></domain>`) != nil {
		t.Fatal("trimmed initiator name was marked")
	}
	blank := hostdevsWithBlankSCSIInitiator(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:lun0"><initiator><iqn name=""/></initiator></source></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "scsi" {
		t.Fatalf("blank initiator name = %+v", blank)
	}
	spaces := hostdevsWithBlankSCSIInitiator(`<domain><devices><hostdev type="scsi"><source protocol="ISCSI" name="iqn.example:lun0"><initiator><iqn name="  "/></initiator></source></hostdev></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "scsi" {
		t.Fatalf("space-only initiator name = %+v", spaces)
	}
	if hostdevsWithBlankSCSIInitiator(`<domain><devices><hostdev type="scsi"><source protocol="adapter" name=""><initiator><iqn name=""/></initiator><adapter name="scsi_host0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("adapter source was marked")
	}
	if hostdevsWithBlankSCSIInitiator(`<domain><devices><hostdev type="scsi"><source name="iqn.example:lun0"><initiator><iqn name=""/></initiator></source></hostdev></devices></domain>`) != nil {
		t.Fatal("source without protocol was marked")
	}
	if hostdevsWithBlankSCSIInitiator(`<domain><devices><hostdev type="scsi"><source protocol="rbd" name="pool/vol"><initiator><iqn name=""/></initiator></source></hostdev></devices></domain>`) != nil {
		t.Fatal("non-iscsi protocol was marked")
	}
	mixed := hostdevsWithBlankSCSIInitiator(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:ok"><initiator><iqn name="iqn.1994-05.com.example:client"/></initiator></source></hostdev><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:blank"><initiator><iqn name=""/><iqn name="  "/></initiator></source></hostdev><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:omit"><initiator><iqn/></initiator></source></hostdev><hostdev type="scsi"><source protocol="adapter"><initiator><iqn name=""/></initiator></source></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "scsi" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithBlankSCSIInitiator(`<domain><devices><hostdev type="pci"><source protocol="iscsi" name="iqn.example:lun0"><initiator><iqn name=""/></initiator></source></hostdev></devices></domain>`) != nil {
		t.Fatal("pci initiator was marked")
	}
	if hostdevsWithBlankSCSIInitiator(`<domain><devices><hostdev type="scsi_host"><source protocol="iscsi"><initiator><iqn name=""/></initiator></source></hostdev></devices></domain>`) != nil {
		t.Fatal("scsi_host initiator was marked")
	}
	if hostdevsWithBlankSCSIInitiator(`<domain><devices><hostdev type="scsi" name=""><source protocol="iscsi" name="iqn.example:lun0"><initiator><iqn name="iqn.1994-05.com.example:client"/></initiator></source></hostdev></devices></domain>`) != nil {
		t.Fatal("hostdev name was treated as the initiator name")
	}
	if hostdevsWithBlankSCSIInitiator(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name=""><initiator><iqn name="iqn.1994-05.com.example:client"/></initiator></source></hostdev></devices></domain>`) != nil {
		t.Fatal("source name was treated as the initiator name")
	}
	if hostdevsWithBlankSCSIInitiator(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:lun0"><initiator name=""><iqn name="iqn.1994-05.com.example:client"/></initiator></source></hostdev></devices></domain>`) != nil {
		t.Fatal("initiator name was treated as the iqn name")
	}
	if hostdevsWithBlankSCSIInitiator(`<domain><devices><disk device="lun"><source protocol="iscsi" name="iqn.example:lun0"><initiator><iqn name=""/></initiator></source><target dev="sdb" bus="scsi"/></disk></devices></domain>`) != nil {
		t.Fatal("disk initiator was marked as a host device")
	}
	if hostdevsWithBlankSCSIInitiator(`<domain><devices><hostdev type="scsi" rawio="yes"><source protocol="iscsi" name="iqn.example:lun0"><auth><secret type="iscsi" usage="libvirt-secret"/></auth><initiator><iqn name="iqn.1994-05.com.example:client"/></initiator></source></hostdev></devices></domain>`) != nil {
		t.Fatal("auth secret was treated as the initiator")
	}
	if hostdevsWithBlankSCSIInitiator("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithBlankSCSIInitiator("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevSCSIInitiator(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevSCSIInitiator": []missingHostdevSCSIInitiator{{Type: "scsi"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevscsiinitiator", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备 SCSI 发起者", "initiator", "iqn", "name", "iscsi", "不显示名称", "不改设备", "data-tip", "没有写明直通设备 SCSI 源名称", "scsi"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "iqn.1994") || strings.Contains(body, "com.example") {
		t.Fatal("rendered notice displayed an initiator name")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevscsiinitiator", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 initiator") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备 SCSI 发起者已填写，没有 initiator 或 iqn name，不是 iSCSI 源，不是 SCSI 直通，没有直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
