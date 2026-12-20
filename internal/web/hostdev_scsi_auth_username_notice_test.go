package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidSCSIAuthUsername(t *testing.T) {
	if hostdevsWithInvalidSCSIAuthUsername(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	if hostdevsWithInvalidSCSIAuthUsername(`<domain><devices><hostdev mode="subsystem" type="scsi" managed="no"><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example" port="3260"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted auth was marked")
	}
	if hostdevsWithInvalidSCSIAuthUsername(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example" port="3260"/><auth type="iscsi"></auth></source></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted username was marked")
	}
	for _, value := range []string{"libvirt", "user_1", "user+name", "user-name", "用户", " user_1 "} {
		xmlText := `<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example" port="3260"/><auth username="` + value + `"/></source></hostdev></devices></domain>`
		if hostdevsWithInvalidSCSIAuthUsername(xmlText) != nil {
			t.Fatalf("username %q was marked", value)
		}
	}
	if hostdevsWithInvalidSCSIAuthUsername(`<domain><devices><hostdev type="SCSI"><source protocol=" iSCSI " name="iqn.example:lun0"><host name="portal.example" port="3260"/><auth username="libvirt"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("trimmed protocol was marked")
	}
	blank := hostdevsWithInvalidSCSIAuthUsername(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example" port="3260"/><auth username=""/></source></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "scsi" {
		t.Fatalf("blank username = %+v", blank)
	}
	spaces := hostdevsWithInvalidSCSIAuthUsername(`<domain><devices><hostdev type="scsi"><source protocol="ISCSI" name="iqn.example:lun0"><host name="portal.example" port="3260"/><auth username="  "/></source></hostdev></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "scsi" {
		t.Fatalf("space-only username = %+v", spaces)
	}
	for _, value := range []string{"user.name", "user name", "user@name", "user/name", "user:name"} {
		xmlText := `<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example" port="3260"/><auth username="` + value + `"/></source></hostdev></devices></domain>`
		got := hostdevsWithInvalidSCSIAuthUsername(xmlText)
		if len(got) != 1 || got[0].Type != "scsi" {
			t.Fatalf("username %q = %+v", value, got)
		}
	}
	if hostdevsWithInvalidSCSIAuthUsername(`<domain><devices><hostdev type="scsi"><source protocol="adapter" name=""><host name="portal.example" port="3260"/><auth username=""/><adapter name="scsi_host0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("adapter source was marked")
	}
	if hostdevsWithInvalidSCSIAuthUsername(`<domain><devices><hostdev type="scsi"><source name="iqn.example:lun0"><host name="portal.example" port="3260"/><auth username=""/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("source without protocol was marked")
	}
	if hostdevsWithInvalidSCSIAuthUsername(`<domain><devices><hostdev type="scsi"><source protocol="rbd" name="pool/vol"><host name="portal.example" port="3260"/><auth username=""/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("non-iscsi protocol was marked")
	}
	mixed := hostdevsWithInvalidSCSIAuthUsername(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:ok"><host name="portal.example" port="3260"/><auth username="libvirt"/></source></hostdev><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:blank"><host name="portal.example" port="3260"/><auth username=""/><auth username="bad name"/></source></hostdev><hostdev type="scsi"><source protocol="iscsi" name="iqn.example:omit"><host name="portal.example" port="3260"/><auth type="iscsi"></auth></source></hostdev><hostdev type="scsi"><source protocol="adapter"><host name="portal.example" port="3260"/><auth username=""/></source></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "scsi" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithInvalidSCSIAuthUsername(`<domain><devices><hostdev type="pci"><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example" port="3260"/><auth username=""/><address domain="0x0000" bus="0x00" slot="0x02" function="0x0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("pci username was marked")
	}
	if hostdevsWithInvalidSCSIAuthUsername(`<domain><devices><hostdev type="scsi_host"><source protocol="iscsi"><host name="portal.example" port="3260"/><auth username=""/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("scsi_host username was marked")
	}
	if hostdevsWithInvalidSCSIAuthUsername(`<domain><devices><hostdev type="scsi" username=""><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example" port="3260"/><auth type="iscsi"></auth></source></hostdev></devices></domain>`) != nil {
		t.Fatal("hostdev username was treated as the auth username")
	}
	if hostdevsWithInvalidSCSIAuthUsername(`<domain><devices><hostdev type="scsi"><source protocol="iscsi" name=""><host name="" port=""><auth username="libvirt"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("blank source host was treated as the auth username")
	}
	if hostdevsWithInvalidSCSIAuthUsername(`<domain><devices><disk device="lun"><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example" port="3260"/><auth username=""/></source><target dev="sdb" bus="scsi"/></disk></devices></domain>`) != nil {
		t.Fatal("disk username was marked as a host device")
	}
	if hostdevsWithInvalidSCSIAuthUsername(`<domain><devices><hostdev type="scsi" rawio="yes"><source protocol="iscsi" name="iqn.example:lun0"><host name="portal.example" port="3260"/><auth username="libvirt"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("rawio was treated as the auth username")
	}
	if hostdevsWithInvalidSCSIAuthUsername("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithInvalidSCSIAuthUsername("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevSCSIAuthUsername(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevSCSIAuthUsername": []missingHostdevSCSIAuthUsername{{Type: "scsi"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevscsiauthusername", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备 SCSI 认证用户", "auth username", "字母、数字、下划线、加号或短横线", "iscsi", "不显示用户名", "不改设备", "data-tip", "没有写明直通设备 SCSI 源端口", "scsi"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "libvirt") || strings.Contains(body, "user.name") {
		t.Fatal("rendered notice displayed a username")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevscsiauthusername", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 auth username") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备 SCSI 认证用户已是字母、数字、下划线、加号或短横线，没有填写 auth username，不是 iSCSI 源，不是 SCSI 直通，没有直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
