package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidRawIO(t *testing.T) {
	if hostdevsWithInvalidRawIO(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	if hostdevsWithInvalidRawIO(`<domain><devices><hostdev mode="subsystem" type="scsi" managed="no"><source><adapter name="scsi_host0"/><address bus="0" target="0" unit="0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted rawio was marked")
	}
	for _, value := range []string{"yes", "no", "YES", "No"} {
		if hostdevsWithInvalidRawIO(`<domain><devices><hostdev type="scsi" rawio="`+value+`"><source><adapter name="scsi_host0"/><address bus="0" target="0" unit="0"/></source></hostdev></devices></domain>`) != nil {
			t.Fatalf("usable rawio %q was marked", value)
		}
	}
	blank := hostdevsWithInvalidRawIO(`<domain><devices><hostdev type="scsi" rawio=""><source><adapter name="scsi_host0"/></source></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "scsi" {
		t.Fatalf("blank rawio = %+v", blank)
	}
	if hostdevsWithInvalidRawIO(`<domain><devices><hostdev type="SCSI" rawio=" yes "><source><adapter name="scsi_host0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("trimmed rawio was marked")
	}
	spaces := hostdevsWithInvalidRawIO(`<domain><devices><hostdev type="scsi" rawio="  "></hostdev></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "scsi" {
		t.Fatalf("space-only rawio = %+v", spaces)
	}
	maybe := hostdevsWithInvalidRawIO(`<domain><devices><hostdev type="scsi" rawio="maybe"></hostdev></devices></domain>`)
	if len(maybe) != 1 || maybe[0].Type != "scsi" {
		t.Fatalf("unknown rawio = %+v", maybe)
	}
	mixed := hostdevsWithInvalidRawIO(`<domain><devices><hostdev type="scsi" rawio="yes"></hostdev><hostdev type="scsi" rawio=""></hostdev><hostdev type="scsi"></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "scsi" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithInvalidRawIO(`<domain><devices><hostdev type="pci" rawio="maybe"><source><address domain="0x0000" bus="0x00" slot="0x02" function="0x0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("pci rawio was marked")
	}
	if hostdevsWithInvalidRawIO(`<domain><devices><hostdev type="scsi_host" rawio="maybe"><source><adapter name="scsi_host0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("scsi_host rawio was marked")
	}
	if hostdevsWithInvalidRawIO(`<domain><devices><hostdev type="scsi"><source rawio="maybe"><adapter name="scsi_host0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("nested rawio was treated as the host device attribute")
	}
	if hostdevsWithInvalidRawIO(`<domain><devices><disk device="lun" rawio="maybe"><source dev="/dev/sdb"/><target dev="sdb" bus="scsi"/></disk></devices></domain>`) != nil {
		t.Fatal("disk rawio was marked as a host device")
	}
	if hostdevsWithInvalidRawIO(`<domain><devices><hostdev type="scsi" sgio="filtered"><teaming type="persistent"/></hostdev></devices></domain>`) != nil {
		t.Fatal("generic IO was treated as rawio")
	}
	if hostdevsWithInvalidRawIO("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithInvalidRawIO("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevRawIO(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevRawIO": []missingHostdevRawIO{{Type: "scsi"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevrawio", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备原始 IO", "rawio", "yes", "no", "不改设备", "data-tip", "没有写明直通设备 SCSI 通用 IO", "scsi"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevrawio", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 rawio") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备原始 IO 已写成 yes 或 no，没有填写 rawio，不是 SCSI 直通，没有直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
