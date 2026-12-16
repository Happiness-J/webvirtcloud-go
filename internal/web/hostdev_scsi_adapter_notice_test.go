package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidSCSIAdapter(t *testing.T) {
	if hostdevsWithInvalidSCSIAdapter(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	if hostdevsWithInvalidSCSIAdapter(`<domain><devices><hostdev mode="subsystem" type="scsi" managed="no"><source protocol="adapter"><address bus="0" target="0" unit="0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted adapter was marked")
	}
	for _, value := range []string{
		`<adapter type="scsi_host" name="scsi_host0"/>`,
		`<adapter type=" SCSI_HOST " name=" scsi_host0 "/>`,
		`<adapter type="scsi_host" parentaddr="scsi_host1"/>`,
		`<adapter type="fc_host" wwpn="naa.5000000000000001"/>`,
		`<adapter type="FC_HOST" wwpn=" NAA.abcdefABCDEF0123 "/>`,
	} {
		xml := `<domain><devices><hostdev type="scsi"><source>` + value + `</source></hostdev></devices></domain>`
		if hostdevsWithInvalidSCSIAdapter(xml) != nil {
			t.Fatalf("usable adapter %s was marked", value)
		}
	}
	blankType := hostdevsWithInvalidSCSIAdapter(`<domain><devices><hostdev type="scsi"><source><adapter type=""/></source></hostdev></devices></domain>`)
	if len(blankType) != 1 || blankType[0].Type != "scsi" {
		t.Fatalf("blank type = %+v", blankType)
	}
	other := hostdevsWithInvalidSCSIAdapter(`<domain><devices><hostdev type="scsi"><source><adapter type="vhost" name="scsi_host0" wwpn="naa.5000000000000001"/></source></hostdev></devices></domain>`)
	if len(other) != 1 || other[0].Type != "scsi" {
		t.Fatalf("other type = %+v", other)
	}
	neither := hostdevsWithInvalidSCSIAdapter(`<domain><devices><hostdev type="scsi"><source><adapter type="scsi_host"/></source></hostdev></devices></domain>`)
	if len(neither) != 1 || neither[0].Type != "scsi" {
		t.Fatalf("scsi_host without identifiers = %+v", neither)
	}
	blankName := hostdevsWithInvalidSCSIAdapter(`<domain><devices><hostdev type="scsi"><source><adapter type="scsi_host" name="  " parentaddr=""/></source></hostdev></devices></domain>`)
	if len(blankName) != 1 || blankName[0].Type != "scsi" {
		t.Fatalf("blank scsi_host identifiers = %+v", blankName)
	}
	blankWWPN := hostdevsWithInvalidSCSIAdapter(`<domain><devices><hostdev type="scsi"><source><adapter type="fc_host" wwpn=""/></source></hostdev></devices></domain>`)
	if len(blankWWPN) != 1 || blankWWPN[0].Type != "scsi" {
		t.Fatalf("blank wwpn = %+v", blankWWPN)
	}
	badWWPN := hostdevsWithInvalidSCSIAdapter(`<domain><devices><hostdev type="scsi"><source><adapter type="fc_host" wwpn="naa.500"/></source></hostdev></devices></domain>`)
	if len(badWWPN) != 1 || badWWPN[0].Type != "scsi" {
		t.Fatalf("short wwpn = %+v", badWWPN)
	}
	missingWWPN := hostdevsWithInvalidSCSIAdapter(`<domain><devices><hostdev type="scsi"><source><adapter type="fc_host" name="scsi_host0"/></source></hostdev></devices></domain>`)
	if len(missingWWPN) != 1 || missingWWPN[0].Type != "scsi" {
		t.Fatalf("fc_host without wwpn = %+v", missingWWPN)
	}
	mixed := hostdevsWithInvalidSCSIAdapter(`<domain><devices><hostdev type="scsi"><source><adapter type="scsi_host" name="scsi_host0"/></source></hostdev><hostdev type="scsi"><source><adapter type="scsi_host"/></source></hostdev><hostdev type="scsi"><source protocol="adapter"></source></hostdev><hostdev type="scsi"><source><adapter type="fc_host" wwpn="naa.5000000000000001"/></source></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "scsi" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithInvalidSCSIAdapter(`<domain><devices><hostdev type="pci"><source><adapter type="scsi_host"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("pci adapter was marked")
	}
	if hostdevsWithInvalidSCSIAdapter(`<domain><devices><hostdev type="scsi_host"><source><adapter type="scsi_host"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("scsi_host device was marked")
	}
	if hostdevsWithInvalidSCSIAdapter(`<domain><devices><hostdev type="scsi" adapter="scsi_host"><source protocol="adapter"><address bus="0" target="0" unit="0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("hostdev attribute was treated as the adapter")
	}
	if hostdevsWithInvalidSCSIAdapter(`<domain><devices><hostdev type="scsi"><source><adapter type="scsi_host" name="scsi_host0"><parentaddr type=""/></adapter></source></hostdev></devices></domain>`) != nil {
		t.Fatal("nested adapter child was treated as the adapter")
	}
	if hostdevsWithInvalidSCSIAdapter(`<domain><devices><disk device="lun"><source><adapter type="scsi_host"/></source><target dev="sdb" bus="scsi"/></disk></devices></domain>`) != nil {
		t.Fatal("disk adapter was marked as a host device")
	}
	if hostdevsWithInvalidSCSIAdapter(`<domain><devices><hostdev type="scsi"><source protocol="adapter" name="iqn.example:lun0"><adapter type="scsi_host" name="scsi_host0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("source protocol was treated as the adapter")
	}
	if hostdevsWithInvalidSCSIAdapter("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithInvalidSCSIAdapter("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevSCSIAdapter(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevSCSIAdapter": []missingHostdevSCSIAdapter{{Type: "scsi"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevscsiadapter", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备 SCSI 适配器", "adapter", "scsi_host", "fc_host", "wwpn", "不改设备", "data-tip", "没有写明直通设备 SCSI 源协议", "scsi", "不显示名称或 wwpn"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, hidden := range []string{"scsi_host0", "naa."} {
		if strings.Contains(body, hidden) {
			t.Fatalf("rendered notice displayed %s", hidden)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevscsiadapter", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 adapter") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备 SCSI 适配器已写明，没有填写 adapter，不是 SCSI 直通，没有直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
