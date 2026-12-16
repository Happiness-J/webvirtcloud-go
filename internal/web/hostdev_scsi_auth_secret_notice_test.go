package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidSCSIAuthSecret(t *testing.T) {
	if hostdevsWithInvalidSCSIAuthSecret(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	if hostdevsWithInvalidSCSIAuthSecret(`<domain><devices><hostdev mode="subsystem" type="scsi" managed="no"><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example" port="3260"/><auth username="libvirt"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted secret was marked")
	}
	uuid := "11111111-2222-3333-4444-555555555555"
	plain := "11111111222233334444555555555555"
	for _, secret := range []string{
		`<secret type="ceph" uuid="` + uuid + `"/>`,
		`<secret type="iscsi" uuid="` + plain + `"/>`,
		`<secret type=" CEPH " usage="libvirt-secret"/>`,
		`<secret type="iSCSI" uuid="bad" usage=" libvirt-secret "/>`,
		`<secret type="ceph" uuid="` + uuid + `" usage="libvirt-secret"/>`,
	} {
		xmlText := `<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example" port="3260"/><auth username="libvirt">` + secret + `</auth></source></hostdev></devices></domain>`
		if hostdevsWithInvalidSCSIAuthSecret(xmlText) != nil {
			t.Fatalf("secret %s was marked", secret)
		}
	}
	if hostdevsWithInvalidSCSIAuthSecret(`<domain><devices><hostdev type="SCSI"><source protocol=" iSCSI " name="iqn.example:lun0"><host name="portal.example" port="3260"/><auth><secret type="iscsi" usage="libvirt-secret"/></auth></source></hostdev></devices></domain>`) != nil {
		t.Fatal("trimmed protocol was marked")
	}
	blankType := hostdevsWithInvalidSCSIAuthSecret(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example" port="3260"/><auth><secret type="" uuid="` + uuid + `"/></auth></source></hostdev></devices></domain>`)
	if len(blankType) != 1 || blankType[0].Type != "scsi" {
		t.Fatalf("blank type = %+v", blankType)
	}
	otherType := hostdevsWithInvalidSCSIAuthSecret(`<domain><devices><hostdev type="scsi"><source protocol="ISCSI" name="iqn.example:lun0"><host name="portal.example" port="3260"/><auth><secret type="passphrase" usage="libvirt-secret"/></auth></source></hostdev></devices></domain>`)
	if len(otherType) != 1 || otherType[0].Type != "scsi" {
		t.Fatalf("other type = %+v", otherType)
	}
	neither := hostdevsWithInvalidSCSIAuthSecret(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example" port="3260"/><auth><secret type="ceph"/></auth></source></hostdev></devices></domain>`)
	if len(neither) != 1 || neither[0].Type != "scsi" {
		t.Fatalf("neither id = %+v", neither)
	}
	blankIDs := hostdevsWithInvalidSCSIAuthSecret(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example" port="3260"/><auth><secret type="iscsi" uuid="  " usage="  "/></auth></source></hostdev></devices></domain>`)
	if len(blankIDs) != 1 || blankIDs[0].Type != "scsi" {
		t.Fatalf("blank ids = %+v", blankIDs)
	}
	badUUID := hostdevsWithInvalidSCSIAuthSecret(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example" port="3260"/><auth><secret type="ceph" uuid="not-a-uuid"/></auth></source></hostdev></devices></domain>`)
	if len(badUUID) != 1 || badUUID[0].Type != "scsi" {
		t.Fatalf("bad uuid = %+v", badUUID)
	}
	if hostdevsWithInvalidSCSIAuthSecret(`<domain><devices><hostdev type="scsi"><source protocol="adapter" name=""><host name="portal.example" port="3260"/><auth><secret type=""/></auth><adapter name="scsi_host0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("adapter source was marked")
	}
	if hostdevsWithInvalidSCSIAuthSecret(`<domain><devices><hostdev type="scsi"><source name="iqn.example:lun0"><host name="portal.example" port="3260"/><auth><secret type="ceph"/></auth></source></hostdev></devices></domain>`) != nil {
		t.Fatal("source without protocol was marked")
	}
	if hostdevsWithInvalidSCSIAuthSecret(`<domain><devices><hostdev type="scsi"><source protocol="rbd" name="pool/vol"><host name="portal.example" port="3260"/><auth><secret type="ceph"/></auth></source></hostdev></devices></domain>`) != nil {
		t.Fatal("non-iscsi protocol was marked")
	}
	mixed := hostdevsWithInvalidSCSIAuthSecret(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:ok"><host name="portal.example" port="3260"/><auth username="libvirt"><secret type="iscsi" usage="libvirt-secret"/></auth></source></hostdev><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:blank"><host name="portal.example" port="3260"/><auth><secret type=""/><secret type="volume" usage="other"/></auth></source></hostdev><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:omit"><host name="portal.example" port="3260"/><auth username="libvirt"/></source></hostdev><hostdev type="scsi"><source protocol="adapter"><host name="portal.example" port="3260"/><auth><secret type=""/></auth></source></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "scsi" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithInvalidSCSIAuthSecret(`<domain><devices><hostdev type="pci"><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example" port="3260"/><auth><secret type=""/><address domain="0x0000" bus="0x00" slot="0x02" function="0x0"/></auth></source></hostdev></devices></domain>`) != nil {
		t.Fatal("pci secret was marked")
	}
	if hostdevsWithInvalidSCSIAuthSecret(`<domain><devices><hostdev type="scsi_host"><source protocol="iscsi"><host name="portal.example" port="3260"/><auth><secret type=""/></auth></source></hostdev></devices></domain>`) != nil {
		t.Fatal("scsi_host secret was marked")
	}
	if hostdevsWithInvalidSCSIAuthSecret(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example" port="3260"/><auth username="libvirt"/></source><secret type=""/></hostdev></devices></domain>`) != nil {
		t.Fatal("secret outside auth was marked")
	}
	if hostdevsWithInvalidSCSIAuthSecret(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name=""><host name="" port=""><auth username=""><secret type="iscsi" usage="libvirt-secret"/></auth></source></hostdev></devices></domain>`) != nil {
		t.Fatal("known secret with a blank username was marked")
	}
	if hostdevsWithInvalidSCSIAuthSecret(`<domain><devices><disk device="lun"><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example" port="3260"/><auth><secret type=""/></auth></source><target dev="sdb" bus="scsi"/></disk></devices></domain>`) != nil {
		t.Fatal("disk secret was marked")
	}
	if hostdevsWithInvalidSCSIAuthSecret(`<domain><devices><hostdev type="scsi" rawio="yes"><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example" port="3260"/><auth username="libvirt"><secret type="ceph" usage="libvirt-secret"/></auth></source></hostdev></devices></domain>`) != nil {
		t.Fatal("rawio secret was marked")
	}
	if hostdevsWithInvalidSCSIAuthSecret("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithInvalidSCSIAuthSecret("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevSCSIAuthSecret(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevSCSIAuthSecret": []missingHostdevSCSIAuthSecret{{Type: "scsi"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevscsiauthsecret", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备 SCSI 认证密钥", "auth secret", "ceph", "iscsi", "uuid", "usage", "不显示密钥", "不改设备", "data-tip", "没有写明直通设备 SCSI 认证用户", "scsi"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "11111111") || strings.Contains(body, "libvirt-secret") {
		t.Fatal("rendered notice displayed a secret")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevscsiauthsecret", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 auth secret") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备 SCSI 认证密钥的 type 已是 ceph 或 iscsi，并已填写合法 uuid 或 usage，没有填写 auth secret，不是 iSCSI 源，不是 SCSI 直通，没有直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
