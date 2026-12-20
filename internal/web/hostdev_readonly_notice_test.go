package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidReadOnly(t *testing.T) {
	if hostdevsWithInvalidReadOnly(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	if hostdevsWithInvalidReadOnly(`<domain><devices><hostdev mode="subsystem" type="scsi" managed="yes"><source><adapter name="scsi_host0"/><address bus="0" target="0" unit="0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted readonly was marked")
	}
	if hostdevsWithInvalidReadOnly(`<domain><devices><hostdev type="scsi"><readonly></readonly><source><adapter name="scsi_host0"/><address bus="0" target="0" unit="0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("empty readonly was marked")
	}
	if hostdevsWithInvalidReadOnly(`<domain><devices><hostdev type="SCSI"><readonly>   </readonly></hostdev></devices></domain>`) != nil {
		t.Fatal("whitespace-only readonly was marked")
	}
	filled := hostdevsWithInvalidReadOnly(`<domain><devices><hostdev type="scsi"><readonly><note>yes</note></readonly></hostdev></devices></domain>`)
	if len(filled) != 1 || filled[0].Type != "scsi" {
		t.Fatalf("readonly with child content = %+v", filled)
	}
	text := hostdevsWithInvalidReadOnly(`<domain><devices><hostdev type="pci"><readonly>yes</readonly></hostdev></devices></domain>`)
	if len(text) != 1 || text[0].Type != "pci" {
		t.Fatalf("readonly with text = %+v", text)
	}
	mixed := hostdevsWithInvalidReadOnly(`<domain><devices><hostdev type="scsi"><readonly/></hostdev><hostdev type="scsi"><readonly>yes</readonly></hostdev><hostdev type="usb"></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "scsi" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithInvalidReadOnly(`<domain><devices><hostdev type="scsi"><source><readonly>yes</readonly></source></hostdev></devices></domain>`) != nil {
		t.Fatal("nested readonly was treated as the host device marker")
	}
	if hostdevsWithInvalidReadOnly(`<domain><devices><disk device="disk"><readonly>yes</readonly><source dev="/dev/sdb"/><target dev="sdb" bus="scsi"/></disk></devices></domain>`) != nil {
		t.Fatal("disk readonly was marked")
	}
	if hostdevsWithInvalidReadOnly(`<domain><devices><hostdev type="pci"><address type="pci"/></hostdev></devices></domain>`) != nil {
		t.Fatal("address type was treated as readonly")
	}
	if hostdevsWithInvalidReadOnly("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithInvalidReadOnly("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevReadOnly(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevReadOnly": []missingHostdevReadOnly{{Type: "scsi"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevreadonly", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备只读", "readonly", "不改设备", "data-tip", "没有写明直通设备地址类型", "scsi"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevreadonly", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 readonly") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备只读已是空元素，没有填写 readonly，没有直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
