package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidShareable(t *testing.T) {
	if hostdevsWithInvalidShareable(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	if hostdevsWithInvalidShareable(`<domain><devices><hostdev mode="subsystem" type="scsi" managed="yes"><source><adapter name="scsi_host0"/><address bus="0" target="0" unit="0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted shareable was marked")
	}
	if hostdevsWithInvalidShareable(`<domain><devices><hostdev type="scsi"><shareable></shareable><source><adapter name="scsi_host0"/><address bus="0" target="0" unit="0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("empty shareable was marked")
	}
	if hostdevsWithInvalidShareable(`<domain><devices><hostdev type="SCSI"><shareable>   </shareable></hostdev></devices></domain>`) != nil {
		t.Fatal("whitespace-only shareable was marked")
	}
	filled := hostdevsWithInvalidShareable(`<domain><devices><hostdev type="scsi"><shareable><note>yes</note></shareable></hostdev></devices></domain>`)
	if len(filled) != 1 || filled[0].Type != "scsi" {
		t.Fatalf("shareable with child content = %+v", filled)
	}
	text := hostdevsWithInvalidShareable(`<domain><devices><hostdev type="pci"><shareable>yes</shareable></hostdev></devices></domain>`)
	if len(text) != 1 || text[0].Type != "pci" {
		t.Fatalf("shareable with text = %+v", text)
	}
	mixed := hostdevsWithInvalidShareable(`<domain><devices><hostdev type="scsi"><shareable/></hostdev><hostdev type="scsi"><shareable>yes</shareable></hostdev><hostdev type="usb"></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "scsi" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithInvalidShareable(`<domain><devices><hostdev type="scsi"><source><shareable>yes</shareable></source></hostdev></devices></domain>`) != nil {
		t.Fatal("nested shareable was treated as the host device marker")
	}
	if hostdevsWithInvalidShareable(`<domain><devices><disk device="disk"><shareable>yes</shareable><source dev="/dev/sdb"/><target dev="sdb" bus="scsi"/></disk></devices></domain>`) != nil {
		t.Fatal("disk shareable was marked")
	}
	if hostdevsWithInvalidShareable(`<domain><devices><hostdev type="pci"><readonly/></hostdev></devices></domain>`) != nil {
		t.Fatal("readonly was treated as shareable")
	}
	if hostdevsWithInvalidShareable("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithInvalidShareable("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevShareable(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevShareable": []missingHostdevShareable{{Type: "scsi"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevshareable", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备可共享", "shareable", "不改设备", "data-tip", "没有写明直通设备只读", "scsi"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevshareable", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 shareable") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备可共享已是空元素，没有填写 shareable，没有直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
