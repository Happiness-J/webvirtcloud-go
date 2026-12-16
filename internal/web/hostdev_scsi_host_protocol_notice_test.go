package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidSCSIHostProtocol(t *testing.T) {
	if hostdevsWithInvalidSCSIHostProtocol(`<domain><devices><hostdev mode="subsystem" type="scsi_host" managed="no"><source protocol="vhost" wwpn="naa.5000000000000001"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("vhost protocol was marked")
	}
	for _, value := range []string{"vhost", "VHOST", " vhost "} {
		if hostdevsWithInvalidSCSIHostProtocol(`<domain><devices><hostdev type="scsi_host"><source protocol="`+value+`"/></source></hostdev></devices></domain>`) != nil {
			t.Fatalf("accepted protocol %q was marked", value)
		}
	}
	blank := hostdevsWithInvalidSCSIHostProtocol(`<domain><devices><hostdev type="scsi_host"><source protocol=""></source></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "scsi_host" {
		t.Fatalf("blank protocol = %+v", blank)
	}
	spaces := hostdevsWithInvalidSCSIHostProtocol(`<domain><devices><hostdev type=" SCSI_HOST "><source protocol="   "></source></hostdev></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "SCSI_HOST" {
		t.Fatalf("spaces = %+v", spaces)
	}
	other := hostdevsWithInvalidSCSIHostProtocol(`<domain><devices><hostdev type="scsi_host"><source protocol="adapter"></source></hostdev></devices></domain>`)
	if len(other) != 1 || other[0].Type != "scsi_host" {
		t.Fatalf("other protocol = %+v", other)
	}
	mixed := hostdevsWithInvalidSCSIHostProtocol(`<domain><devices><hostdev type="scsi_host"><source protocol="vhost"/></hostdev><hostdev type="scsi_host"><source protocol="iscsi"/></hostdev><hostdev type="scsi_host"><source wwpn="naa.5000000000000001"/></hostdev><hostdev type="scsi_host"><source protocol="vhost"/></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "scsi_host" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithInvalidSCSIHostProtocol(`<domain><devices><hostdev type="scsi"><source protocol="maybe"><adapter name="scsi_host0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("scsi protocol was marked")
	}
	if hostdevsWithInvalidSCSIHostProtocol(`<domain><devices><hostdev type="scsi_host" protocol="adapter"><source wwpn="naa.5000000000000001"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("protocol outside source was marked")
	}
	if hostdevsWithInvalidSCSIHostProtocol(`<domain><devices><interface type="hostdev"><source protocol="adapter"/></interface></devices></domain>`) != nil {
		t.Fatal("guest interface was treated as a host device")
	}
	if hostdevsWithInvalidSCSIHostProtocol("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithInvalidSCSIHostProtocol("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevSCSIHostProtocol(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevSCSIHostProtocol": []missingHostdevSCSIHostProtocol{{Type: "scsi_host"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevscsihostprotocol", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备主机协议", "scsi_host", "source", "protocol", "vhost", "不改设备", "data-tip", "没有写明直通设备主机 WWPN", "不显示协议"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, hidden := range []string{"naa.", "5000000000000001"} {
		if strings.Contains(body, hidden) {
			t.Fatalf("rendered host value fragment %s", hidden)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevscsihostprotocol", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 source 的 protocol") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备主机协议已写成 vhost，没有填写 protocol，不是 scsi_host，没有直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
