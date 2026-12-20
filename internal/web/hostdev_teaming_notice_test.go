package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidTeaming(t *testing.T) {
	if hostdevsWithInvalidTeaming(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	if hostdevsWithInvalidTeaming(`<domain><devices><hostdev mode="subsystem" type="pci" managed="yes"><source><address domain="0x0000" bus="0x01" slot="0x00" function="0x0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted teaming was marked")
	}
	if hostdevsWithInvalidTeaming(`<domain><devices><hostdev type="pci"><teaming type="persistent"/></hostdev></devices></domain>`) != nil {
		t.Fatal("persistent teaming was marked")
	}
	if hostdevsWithInvalidTeaming(`<domain><devices><hostdev type="pci"><teaming type="transient" persistent="ua-net0"/></hostdev></devices></domain>`) != nil {
		t.Fatal("transient teaming with an alias was marked")
	}
	if hostdevsWithInvalidTeaming(`<domain><devices><hostdev type="PCI"><teaming type="persistent"></teaming></hostdev></devices></domain>`) != nil {
		t.Fatal("uppercase PCI persistent teaming was marked")
	}
	blank := hostdevsWithInvalidTeaming(`<domain><devices><hostdev type="pci"><teaming type=""/></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "pci" {
		t.Fatalf("blank type = %+v", blank)
	}
	missing := hostdevsWithInvalidTeaming(`<domain><devices><hostdev type="pci"><teaming></teaming></hostdev></devices></domain>`)
	if len(missing) != 1 || missing[0].Type != "pci" {
		t.Fatalf("missing type = %+v", missing)
	}
	if hostdevsWithInvalidTeaming(`<domain><devices><hostdev type="pci"><teaming type=" persistent "/></hostdev></devices></domain>`) != nil {
		t.Fatal("attribute whitespace that XML collapses was marked")
	}
	other := hostdevsWithInvalidTeaming(`<domain><devices><hostdev type="pci"><teaming type="maybe"/></hostdev></devices></domain>`)
	if len(other) != 1 || other[0].Type != "pci" {
		t.Fatalf("unknown type = %+v", other)
	}
	extra := hostdevsWithInvalidTeaming(`<domain><devices><hostdev type="pci"><teaming type="persistent" persistent="ua-net0"/></hostdev></devices></domain>`)
	if len(extra) != 1 || extra[0].Type != "pci" {
		t.Fatalf("persistent with alias = %+v", extra)
	}
	child := hostdevsWithInvalidTeaming(`<domain><devices><hostdev type="pci"><teaming type="persistent"><note>yes</note></teaming></hostdev></devices></domain>`)
	if len(child) != 1 || child[0].Type != "pci" {
		t.Fatalf("teaming with child content = %+v", child)
	}
	emptyAlias := hostdevsWithInvalidTeaming(`<domain><devices><hostdev type="pci"><teaming type="transient" persistent=""/></hostdev></devices></domain>`)
	if len(emptyAlias) != 1 || emptyAlias[0].Type != "pci" {
		t.Fatalf("empty persistent alias = %+v", emptyAlias)
	}
	missingAlias := hostdevsWithInvalidTeaming(`<domain><devices><hostdev type="pci"><teaming type="transient"/></hostdev></devices></domain>`)
	if len(missingAlias) != 1 || missingAlias[0].Type != "pci" {
		t.Fatalf("missing persistent alias = %+v", missingAlias)
	}
	paddedAlias := hostdevsWithInvalidTeaming(`<domain><devices><hostdev type="pci"><teaming type="transient" persistent=" ua-net0 "/></hostdev></devices></domain>`)
	if len(paddedAlias) != 1 || paddedAlias[0].Type != "pci" {
		t.Fatalf("padded persistent alias = %+v", paddedAlias)
	}
	spacedAlias := hostdevsWithInvalidTeaming(`<domain><devices><hostdev type="pci"><teaming type="transient" persistent="ua net0"/></hostdev></devices></domain>`)
	if len(spacedAlias) != 1 || spacedAlias[0].Type != "pci" {
		t.Fatalf("spaced persistent alias = %+v", spacedAlias)
	}
	mixed := hostdevsWithInvalidTeaming(`<domain><devices><hostdev type="pci"><teaming type="persistent"/></hostdev><hostdev type="pci"><teaming type="transient" persistent=""/></hostdev><hostdev type="usb"><teaming type="maybe"/></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "pci" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithInvalidTeaming(`<domain><devices><hostdev type="usb"><teaming type="maybe"/></hostdev></devices></domain>`) != nil {
		t.Fatal("non-PCI host device was marked")
	}
	if hostdevsWithInvalidTeaming(`<domain><devices><hostdev type="scsi"><teaming type="transient" persistent=""/></hostdev></devices></domain>`) != nil {
		t.Fatal("SCSI host device was marked")
	}
	if hostdevsWithInvalidTeaming(`<domain><devices><interface type="network"><teaming type="maybe"/></interface></devices></domain>`) != nil {
		t.Fatal("interface teaming was marked")
	}
	if hostdevsWithInvalidTeaming(`<domain><devices><hostdev type="pci"><source><teaming type="maybe"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("nested teaming was treated as the host device team")
	}
	if hostdevsWithInvalidTeaming(`<domain><devices><hostdev type="pci"><shareable/></hostdev></devices></domain>`) != nil {
		t.Fatal("shareable was treated as teaming")
	}
	if hostdevsWithInvalidTeaming("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithInvalidTeaming("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevTeaming(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevTeaming": []missingHostdevTeaming{{Type: "pci"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevteaming", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备组队", "teaming", "persistent", "transient", "不改设备", "不显示别名", "data-tip", "没有写明直通设备可共享", "pci"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"ua-net0", "persistent=\"ua"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered an alias via %s", secret)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevteaming", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 teaming") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备组队已写明，没有填写 teaming，不是 PCI 直通，没有直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
