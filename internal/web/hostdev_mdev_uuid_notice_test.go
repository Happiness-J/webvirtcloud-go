package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidMdevUUID(t *testing.T) {
	valid := "12345678-1234-1234-1234-123456789abc"
	compact := "12345678123412341234123456789abc"
	if hostdevsWithInvalidMdevUUID(`<domain><devices><hostdev mode="subsystem" type="mdev" model="vfio-pci" managed="yes"><source><address uuid="`+valid+`"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("hyphenated uuid marked")
	}
	if hostdevsWithInvalidMdevUUID(`<domain><devices><hostdev type="mdev"><source><address uuid=" `+compact+` "/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("compact uuid marked")
	}
	if hostdevsWithInvalidMdevUUID(`<domain><devices><hostdev type=" MDEV "><source><address uuid=" `+strings.ToUpper(valid)+` "/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("uppercase uuid marked")
	}
	blank := hostdevsWithInvalidMdevUUID(`<domain><devices><hostdev type="mdev" model="vfio-pci"><source><address uuid=""/></source></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "mdev" {
		t.Fatalf("blank uuid = %+v", blank)
	}
	spaces := hostdevsWithInvalidMdevUUID(`<domain><devices><hostdev type=" MDEV "><source><address uuid="   "/></source></hostdev></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "MDEV" {
		t.Fatalf("spaced uuid = %+v", spaces)
	}
	shortID := hostdevsWithInvalidMdevUUID(`<domain><devices><hostdev type="mdev"><source><address uuid="12345678-1234-1234-1234"/></source></hostdev></devices></domain>`)
	if len(shortID) != 1 || shortID[0].Type != "mdev" {
		t.Fatalf("short uuid = %+v", shortID)
	}
	other := hostdevsWithInvalidMdevUUID(`<domain><devices><hostdev type="mdev"><source><address uuid="not-a-uuid"/></source></hostdev></devices></domain>`)
	if len(other) != 1 || other[0].Type != "mdev" {
		t.Fatalf("other uuid = %+v", other)
	}
	mixed := hostdevsWithInvalidMdevUUID(`<domain><devices><hostdev type="mdev"><source><address uuid="` + valid + `"/></source></hostdev><hostdev type="mdev"><source><address uuid=""/></source></hostdev><hostdev type="mdev"><source><address type="pci"/></source></hostdev><hostdev type="mdev" model="vfio-ap"></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "mdev" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithInvalidMdevUUID(`<domain><devices><hostdev type="pci"><source><address domain="0x0000" bus="0x00" slot="0x02" function="0x0" uuid=""/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("pci uuid marked")
	}
	if hostdevsWithInvalidMdevUUID(`<domain><devices><hostdev type="scsi"><source><address bus="0" target="0" unit="0" uuid="bad"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("scsi uuid marked")
	}
	if hostdevsWithInvalidMdevUUID(`<domain><devices><hostdev type="mdev" uuid=""><source><address type="pci"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("hostdev uuid attribute marked")
	}
	if hostdevsWithInvalidMdevUUID(`<domain><devices><hostdev type="mdev"><source uuid="bad"><address type="pci"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("source uuid attribute marked")
	}
	if hostdevsWithInvalidMdevUUID(`<domain><devices><memory model="dimm"><uuid></uuid></memory></devices></domain>`) != nil {
		t.Fatal("memory uuid marked")
	}
	if hostdevsWithInvalidMdevUUID(`<domain><uuid></uuid><devices><hostdev type="mdev"><source><address type="pci"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("guest uuid marked")
	}
	if hostdevsWithInvalidMdevUUID("<not") != nil {
		t.Fatal("invalid xml marked")
	}
	if hostdevsWithInvalidMdevUUID("  ") != nil {
		t.Fatal("blank xml marked")
	}
}

func TestVMDetailRendersMissingHostdevMdevUUID(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevMdevUUID": []missingHostdevMdevUUID{{Type: "mdev"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevmdevuuid", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{
		"没有写明直通设备中介标识",
		"没有 uuid 属性不标",
		"不是 mdev 不标",
		"32 位十六进制",
		"带连字符",
		"没有写明直通设备中介型号",
		"不显示标识",
		"不改设备",
		"<code>mdev</code>",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in %s", want, body)
		}
	}
	if strings.Contains(body, "12345678") || strings.Contains(body, "not-a-uuid") {
		t.Fatalf("identifier notice shows an identifier: %s", body)
	}

	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevmdevuuid", empty); err != nil {
		t.Fatal(err)
	}
	quiet := rendered.String()
	if strings.Contains(quiet, "<li>") || strings.Contains(quiet, "<code>") {
		t.Fatalf("empty page listed a device: %s", quiet)
	}
	if !strings.Contains(quiet, "没有填写 uuid") || !strings.Contains(quiet, "不是 mdev") {
		t.Fatalf("empty page = %s", quiet)
	}
}
