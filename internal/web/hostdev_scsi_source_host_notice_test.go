package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithBlankSCSISourceHost(t *testing.T) {
	if hostdevsWithBlankSCSISourceHost(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	if hostdevsWithBlankSCSISourceHost(`<domain><devices><hostdev mode="subsystem" type="scsi" managed="no"><source protocol="iscsi" name="iqn.example:lun0"></source></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted host was marked")
	}
	if hostdevsWithBlankSCSISourceHost(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:lun0"><host port="3260"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted host name was marked")
	}
	if hostdevsWithBlankSCSISourceHost(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example" port="3260"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("filled host name was marked")
	}
	if hostdevsWithBlankSCSISourceHost(`<domain><devices><hostdev type="SCSI"><source protocol=" iSCSI " name="iqn.example:lun0"><host name=" portal.example "/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("trimmed host name was marked")
	}
	blank := hostdevsWithBlankSCSISourceHost(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:lun0"><host name=""/></source></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "scsi" {
		t.Fatalf("blank host name = %+v", blank)
	}
	spaces := hostdevsWithBlankSCSISourceHost(`<domain><devices><hostdev type="scsi"><source protocol="ISCSI" name="iqn.example:lun0"><host name="  " port="3260"/></source></hostdev></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "scsi" {
		t.Fatalf("space-only host name = %+v", spaces)
	}
	if hostdevsWithBlankSCSISourceHost(`<domain><devices><hostdev type="scsi"><source protocol="adapter" name=""><host name=""/><adapter name="scsi_host0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("adapter source was marked")
	}
	if hostdevsWithBlankSCSISourceHost(`<domain><devices><hostdev type="scsi"><source name="iqn.example:lun0"><host name=""/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("source without protocol was marked")
	}
	if hostdevsWithBlankSCSISourceHost(`<domain><devices><hostdev type="scsi"><source protocol="rbd" name="pool/vol"><host name=""/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("non-iscsi protocol was marked")
	}
	mixed := hostdevsWithBlankSCSISourceHost(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:ok"><host name="portal.example"/></source></hostdev><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:blank"><host name=""/><host name="also-blank"/></source></hostdev><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:omit"><host port="3260"/></source></hostdev><hostdev type="scsi"><source protocol="adapter"><host name=""/></source></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "scsi" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithBlankSCSISourceHost(`<domain><devices><hostdev type="pci"><source protocol="iscsi" name="iqn.example:lun0"><host name=""><address domain="0x0000" bus="0x00" slot="0x02" function="0x0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("pci host name was marked")
	}
	if hostdevsWithBlankSCSISourceHost(`<domain><devices><hostdev type="scsi_host"><source protocol="iscsi"><host name=""/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("scsi_host host name was marked")
	}
	if hostdevsWithBlankSCSISourceHost(`<domain><devices><hostdev type="scsi" name=""><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("hostdev name was treated as the host attribute")
	}
	if hostdevsWithBlankSCSISourceHost(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name=""><host name="portal.example"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("source name was treated as the host name")
	}
	if hostdevsWithBlankSCSISourceHost(`<domain><devices><disk device="lun"><source protocol="iscsi" name="iqn.example:lun0"><host name=""/></source><target dev="sdb" bus="scsi"/></disk></devices></domain>`) != nil {
		t.Fatal("disk host was marked as a host device")
	}
	if hostdevsWithBlankSCSISourceHost(`<domain><devices><hostdev type="scsi" rawio="yes"><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("rawio was treated as the source host")
	}
	if hostdevsWithBlankSCSISourceHost("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithBlankSCSISourceHost("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevSCSISourceHost(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevSCSISourceHost": []missingHostdevSCSISourceHost{{Type: "scsi"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevscsisourcehost", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备 SCSI 源主机", "host name", "iscsi", "不改设备", "data-tip", "没有写明直通设备 SCSI 源名称", "scsi", "不显示主机名"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "portal") {
		t.Fatal("rendered notice displayed a host name")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevscsisourcehost", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 host name") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备 SCSI 源主机已填写，没有填写 host name，不是 iSCSI 源，不是 SCSI 直通，没有直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
