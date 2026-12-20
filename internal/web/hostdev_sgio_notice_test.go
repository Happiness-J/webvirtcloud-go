package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidSGIO(t *testing.T) {
	if hostdevsWithInvalidSGIO(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	if hostdevsWithInvalidSGIO(`<domain><devices><hostdev mode="subsystem" type="scsi" managed="no"><source><adapter name="scsi_host0"/><address bus="0" target="0" unit="0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted sgio was marked")
	}
	for _, value := range []string{"filtered", "unfiltered", "FILTERED", "Unfiltered"} {
		if hostdevsWithInvalidSGIO(`<domain><devices><hostdev type="scsi" sgio="`+value+`"><source><adapter name="scsi_host0"/><address bus="0" target="0" unit="0"/></source></hostdev></devices></domain>`) != nil {
			t.Fatalf("usable sgio %q was marked", value)
		}
	}
	blank := hostdevsWithInvalidSGIO(`<domain><devices><hostdev type="scsi" sgio=""><source><adapter name="scsi_host0"/></source></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "scsi" {
		t.Fatalf("blank sgio = %+v", blank)
	}
	if hostdevsWithInvalidSGIO(`<domain><devices><hostdev type="SCSI" sgio=" filtered "><source><adapter name="scsi_host0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("trimmed sgio was marked")
	}
	spaces := hostdevsWithInvalidSGIO(`<domain><devices><hostdev type="scsi" sgio="  "></hostdev></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "scsi" {
		t.Fatalf("space-only sgio = %+v", spaces)
	}
	maybe := hostdevsWithInvalidSGIO(`<domain><devices><hostdev type="scsi" sgio="virtio-scsilun"></hostdev></devices></domain>`)
	if len(maybe) != 1 || maybe[0].Type != "scsi" {
		t.Fatalf("unknown sgio = %+v", maybe)
	}
	mixed := hostdevsWithInvalidSGIO(`<domain><devices><hostdev type="scsi" sgio="filtered"></hostdev><hostdev type="scsi" sgio=""></hostdev><hostdev type="scsi"></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "scsi" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithInvalidSGIO(`<domain><devices><hostdev type="pci" sgio="maybe"><source><address domain="0x0000" bus="0x00" slot="0x02" function="0x0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("pci sgio was marked")
	}
	if hostdevsWithInvalidSGIO(`<domain><devices><hostdev type="scsi_host" sgio="maybe"><source><adapter name="scsi_host0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("scsi_host sgio was marked")
	}
	if hostdevsWithInvalidSGIO(`<domain><devices><hostdev type="scsi"><source sgio="maybe"><adapter name="scsi_host0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("nested sgio was treated as the host device attribute")
	}
	if hostdevsWithInvalidSGIO(`<domain><devices><disk device="lun" sgio="maybe"><source dev="/dev/sdb"/><target dev="sdb" bus="scsi"/></disk></devices></domain>`) != nil {
		t.Fatal("disk sgio was marked as a host device")
	}
	if hostdevsWithInvalidSGIO(`<domain><devices><hostdev type="scsi" rawio="yes"><teaming type="persistent"/></hostdev></devices></domain>`) != nil {
		t.Fatal("teaming was treated as sgio")
	}
	if hostdevsWithInvalidSGIO("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithInvalidSGIO("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevSGIO(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevSGIO": []missingHostdevSGIO{{Type: "scsi"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevsgio", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备 SCSI 通用 IO", "sgio", "filtered", "unfiltered", "不改设备", "data-tip", "没有写明直通设备组队", "scsi"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevsgio", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 sgio") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备 SCSI 通用 IO 已写成 filtered 或 unfiltered，没有填写 sgio，不是 SCSI 直通，没有直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
