package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidSCSIHostWWPN(t *testing.T) {
	if hostdevsWithInvalidSCSIHostWWPN(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	if hostdevsWithInvalidSCSIHostWWPN(`<domain><devices><hostdev mode="subsystem" type="scsi_host" managed="no"><source protocol="vhost"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("source without wwpn was marked")
	}
	for _, value := range []string{"naa.5000000000000001", "NAA.abcdefABCDEF0123", " naa.0123456789abcdef ", "naa.FFFFFFFFFFFFFFFF"} {
		xml := `<domain><devices><hostdev type="scsi_host"><source wwpn="` + value + `"/></hostdev></devices></domain>`
		if hostdevsWithInvalidSCSIHostWWPN(xml) != nil {
			t.Fatalf("usable wwpn %q was marked", value)
		}
	}
	blank := hostdevsWithInvalidSCSIHostWWPN(`<domain><devices><hostdev type="scsi_host"><source wwpn=""/></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "scsi_host" {
		t.Fatalf("blank wwpn = %+v", blank)
	}
	spaces := hostdevsWithInvalidSCSIHostWWPN(`<domain><devices><hostdev type=" SCSI_HOST "><source wwpn="   "/></hostdev></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "SCSI_HOST" {
		t.Fatalf("spaces = %+v", spaces)
	}
	short := hostdevsWithInvalidSCSIHostWWPN(`<domain><devices><hostdev type="scsi_host"><source wwpn="naa.500"/></hostdev></devices></domain>`)
	if len(short) != 1 || short[0].Type != "scsi_host" {
		t.Fatalf("short = %+v", short)
	}
	long := hostdevsWithInvalidSCSIHostWWPN(`<domain><devices><hostdev type="scsi_host"><source wwpn="naa.50000000000000001"/></hostdev></devices></domain>`)
	if len(long) != 1 || long[0].Type != "scsi_host" {
		t.Fatalf("long = %+v", long)
	}
	plain := hostdevsWithInvalidSCSIHostWWPN(`<domain><devices><hostdev type="scsi_host"><source wwpn="5000000000000001"/></hostdev></devices></domain>`)
	if len(plain) != 1 || plain[0].Type != "scsi_host" {
		t.Fatalf("plain = %+v", plain)
	}
	other := hostdevsWithInvalidSCSIHostWWPN(`<domain><devices><hostdev type="scsi_host"><source wwpn="wwn.5000000000000001"/></hostdev></devices></domain>`)
	if len(other) != 1 || other[0].Type != "scsi_host" {
		t.Fatalf("other prefix = %+v", other)
	}
	mixed := hostdevsWithInvalidSCSIHostWWPN(`<domain><devices><hostdev type="scsi_host"><source wwpn="naa.5000000000000001"/></hostdev><hostdev type="scsi_host"><source wwpn=""/></hostdev><hostdev type="scsi_host"><source protocol="vhost"/></hostdev><hostdev type="scsi_host"><source wwpn="naa.abcdefABCDEF0123"/></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "scsi_host" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithInvalidSCSIHostWWPN(`<domain><devices><hostdev type="scsi"><source wwpn="naa.500"/></hostdev></devices></domain>`) != nil {
		t.Fatal("scsi device was marked")
	}
	if hostdevsWithInvalidSCSIHostWWPN(`<domain><devices><hostdev type="pci"><source wwpn=""/></hostdev></devices></domain>`) != nil {
		t.Fatal("pci device was marked")
	}
	if hostdevsWithInvalidSCSIHostWWPN(`<domain><devices><hostdev type="scsi_host" wwpn="naa.500"><source protocol="vhost"/></hostdev></devices></domain>`) != nil {
		t.Fatal("hostdev attribute was treated as the source wwpn")
	}
	if hostdevsWithInvalidSCSIHostWWPN(`<domain><devices><hostdev type="scsi_host"><source protocol="vhost" wwpn="naa.5000000000000001"/></hostdev></devices></domain>`) != nil {
		t.Fatal("usable source wwpn was marked because of protocol")
	}
	if hostdevsWithInvalidSCSIHostWWPN(`<domain><devices><hostdev type="scsi"><source><adapter type="fc_host" wwpn="naa.500"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("adapter wwpn was treated as the host wwpn")
	}
	if hostdevsWithInvalidSCSIHostWWPN(`<domain><devices><hostdev type="scsi_host"><source><adapter type="fc_host" wwpn="naa.500"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("adapter wwpn on scsi_host was marked")
	}
	if hostdevsWithInvalidSCSIHostWWPN(`<domain><devices><interface type="hostdev"><source wwpn="naa.500"/></interface></devices></domain>`) != nil {
		t.Fatal("interface source wwpn was marked as a host device")
	}
	if hostdevsWithInvalidSCSIHostWWPN("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithInvalidSCSIHostWWPN("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevSCSIHostWWPN(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevSCSIHostWWPN": []missingHostdevSCSIHostWWPN{{Type: "scsi_host"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevscsihostwwpn", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备主机 WWPN", "scsi_host", "source", "wwpn", "naa", "16 位十六进制", "不改设备", "data-tip", "没有写明直通设备类型", "不显示 wwpn"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, hidden := range []string{"naa.", "5000000000000001"} {
		if strings.Contains(body, hidden) {
			t.Fatalf("rendered wwpn fragment %s", hidden)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevscsihostwwpn", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 source 的 wwpn") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备主机 WWPN 已是 naa 加 16 位十六进制，没有填写 wwpn，不是 scsi_host，没有直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
