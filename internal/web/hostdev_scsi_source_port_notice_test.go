package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidSCSISourcePort(t *testing.T) {
	if hostdevsWithInvalidSCSISourcePort(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	if hostdevsWithInvalidSCSISourcePort(`<domain><devices><hostdev mode="subsystem" type="scsi" managed="no"><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted host was marked")
	}
	if hostdevsWithInvalidSCSISourcePort(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted port was marked")
	}
	for _, value := range []string{"0", "3260", "65535", " 3260 "} {
		xmlText := `<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example" port="` + value + `"/></source></hostdev></devices></domain>`
		if hostdevsWithInvalidSCSISourcePort(xmlText) != nil {
			t.Fatalf("port %q was marked", value)
		}
	}
	if hostdevsWithInvalidSCSISourcePort(`<domain><devices><hostdev type="SCSI"><source protocol=" iSCSI " name="iqn.example:lun0"><host name="portal.example" port="3260"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("trimmed protocol was marked")
	}
	blank := hostdevsWithInvalidSCSISourcePort(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example" port=""/></source></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "scsi" {
		t.Fatalf("blank port = %+v", blank)
	}
	spaces := hostdevsWithInvalidSCSISourcePort(`<domain><devices><hostdev type="scsi"><source protocol="ISCSI" name="iqn.example:lun0"><host name="portal.example" port="  "/></source></hostdev></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "scsi" {
		t.Fatalf("space-only port = %+v", spaces)
	}
	for _, value := range []string{"-1", "65536", "03260", "3260a", "32.60", "+3260"} {
		xmlText := `<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example" port="` + value + `"/></source></hostdev></devices></domain>`
		got := hostdevsWithInvalidSCSISourcePort(xmlText)
		if len(got) != 1 || got[0].Type != "scsi" {
			t.Fatalf("port %q = %+v", value, got)
		}
	}
	if hostdevsWithInvalidSCSISourcePort(`<domain><devices><hostdev type="scsi"><source protocol="adapter" name=""><host name="portal.example" port=""/><adapter name="scsi_host0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("adapter source was marked")
	}
	if hostdevsWithInvalidSCSISourcePort(`<domain><devices><hostdev type="scsi"><source name="iqn.example:lun0"><host name="portal.example" port=""/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("source without protocol was marked")
	}
	if hostdevsWithInvalidSCSISourcePort(`<domain><devices><hostdev type="scsi"><source protocol="rbd" name="pool/vol"><host name="portal.example" port=""/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("non-iscsi protocol was marked")
	}
	mixed := hostdevsWithInvalidSCSISourcePort(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:ok"><host name="portal.example" port="3260"/></source></hostdev><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:blank"><host name="portal.example" port=""/><host name="also" port="bad"/></source></hostdev><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:omit"><host name="portal.example"/></source></hostdev><hostdev type="scsi"><source protocol="adapter"><host name="portal.example" port=""/></source></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "scsi" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithInvalidSCSISourcePort(`<domain><devices><hostdev type="pci"><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example" port=""><address domain="0x0000" bus="0x00" slot="0x02" function="0x0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("pci port was marked")
	}
	if hostdevsWithInvalidSCSISourcePort(`<domain><devices><hostdev type="scsi_host"><source protocol="iscsi"><host name="portal.example" port=""/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("scsi_host port was marked")
	}
	if hostdevsWithInvalidSCSISourcePort(`<domain><devices><hostdev type="scsi" port=""><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example" port="3260"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("hostdev port was treated as the host port")
	}
	if hostdevsWithInvalidSCSISourcePort(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name=""><host name="" port="3260"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("blank host name was treated as the source port")
	}
	if hostdevsWithInvalidSCSISourcePort(`<domain><devices><disk device="lun"><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example" port=""/></source><target dev="sdb" bus="scsi"/></disk></devices></domain>`) != nil {
		t.Fatal("disk port was marked as a host device")
	}
	if hostdevsWithInvalidSCSISourcePort(`<domain><devices><hostdev type="scsi" rawio="yes"><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example" port="3260"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("rawio was treated as the source port")
	}
	if hostdevsWithInvalidSCSISourcePort("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithInvalidSCSISourcePort("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevSCSISourcePort(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevSCSISourcePort": []missingHostdevSCSISourcePort{{Type: "scsi"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevscsisourceport", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备 SCSI 源端口", "host port", "0 到 65535", "iscsi", "不改设备", "data-tip", "没有写明直通设备 SCSI 源主机", "scsi"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "portal") || strings.Contains(body, "3260") {
		t.Fatal("rendered notice displayed a host or port")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevscsisourceport", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 host port") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备 SCSI 源端口已是 0 到 65535，没有填写 host port，不是 iSCSI 源，不是 SCSI 直通，没有直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
