package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidROMBar(t *testing.T) {
	if hostdevsWithInvalidROMBar(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	if hostdevsWithInvalidROMBar(`<domain><devices><hostdev mode="subsystem" type="pci" managed="yes"></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted rom was marked")
	}
	if hostdevsWithInvalidROMBar(`<domain><devices><hostdev type="pci"><rom enabled="yes"></rom></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted bar was marked")
	}
	for _, value := range []string{"on", "off", "ON", "Off"} {
		if hostdevsWithInvalidROMBar(`<domain><devices><hostdev type="pci"><rom bar="`+value+`"></rom></hostdev></devices></domain>`) != nil {
			t.Fatalf("usable bar %q was marked", value)
		}
	}
	blank := hostdevsWithInvalidROMBar(`<domain><devices><hostdev type="usb"><rom bar=""></rom></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "usb" {
		t.Fatalf("blank bar = %+v", blank)
	}
	if hostdevsWithInvalidROMBar(`<domain><devices><hostdev type="pci"><rom bar=" off "></rom></hostdev></devices></domain>`) != nil {
		t.Fatal("trimmed bar was marked")
	}
	spaces := hostdevsWithInvalidROMBar(`<domain><devices><hostdev type="scsi"><rom bar="  "></rom></hostdev></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "scsi" {
		t.Fatalf("space-only bar = %+v", spaces)
	}
	maybe := hostdevsWithInvalidROMBar(`<domain><devices><hostdev type="pci"><rom bar="maybe"></rom></hostdev></devices></domain>`)
	if len(maybe) != 1 || maybe[0].Type != "pci" {
		t.Fatalf("unknown bar = %+v", maybe)
	}
	mixed := hostdevsWithInvalidROMBar(`<domain><devices><hostdev type="pci"><rom bar="on"></rom></hostdev><hostdev type="usb"><rom bar=""></rom></hostdev><hostdev type="scsi"><rom></rom></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "usb" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithInvalidROMBar(`<domain><devices><hostdev type="pci" startupPolicy="optional"><rom enabled="no" file="/rom.bin"></rom></hostdev></devices></domain>`) != nil {
		t.Fatal("startup policy or rom enabled was treated as bar")
	}
	if hostdevsWithInvalidROMBar(`<domain><devices><hostdev type="pci"><source><rom bar=""></rom></source></hostdev></devices></domain>`) != nil {
		t.Fatal("nested bar was treated as the device rom")
	}
	if hostdevsWithInvalidROMBar(`<domain><devices><interface type="bridge"><rom bar=""></rom></interface></devices></domain>`) != nil {
		t.Fatal("interface rom was marked as a host device")
	}
	unnamed := hostdevsWithInvalidROMBar(`<domain><devices><hostdev><rom bar=""></rom></hostdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Type != "" {
		t.Fatalf("unnamed host device = %+v", unnamed)
	}
	if hostdevsWithInvalidROMBar("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithInvalidROMBar("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevROMBar(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevROMBar": []missingHostdevROMBar{{Type: "pci"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevrombar", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备启动映像基址", "rom bar", "不改设备", "data-tip", "没有写明直通设备启动映像", "pci", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevrombar", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 rom bar") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备启动映像基址已写成 on 或 off，没有填写 bar，没有直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
