package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidROMEnabled(t *testing.T) {
	if hostdevsWithInvalidROMEnabled(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	if hostdevsWithInvalidROMEnabled(`<domain><devices><hostdev mode="subsystem" type="pci" managed="yes"></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted rom was marked")
	}
	if hostdevsWithInvalidROMEnabled(`<domain><devices><hostdev type="pci"><rom bar="on"></rom></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted enabled was marked")
	}
	for _, value := range []string{"yes", "no", "YES", "No"} {
		if hostdevsWithInvalidROMEnabled(`<domain><devices><hostdev type="pci"><rom enabled="`+value+`"></rom></hostdev></devices></domain>`) != nil {
			t.Fatalf("usable enabled %q was marked", value)
		}
	}
	blank := hostdevsWithInvalidROMEnabled(`<domain><devices><hostdev type="usb"><rom enabled=""></rom></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "usb" {
		t.Fatalf("blank enabled = %+v", blank)
	}
	if hostdevsWithInvalidROMEnabled(`<domain><devices><hostdev type="pci"><rom enabled=" no "></rom></hostdev></devices></domain>`) != nil {
		t.Fatal("trimmed enabled was marked")
	}
	spaces := hostdevsWithInvalidROMEnabled(`<domain><devices><hostdev type="scsi"><rom enabled="  "></rom></hostdev></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "scsi" {
		t.Fatalf("space-only enabled = %+v", spaces)
	}
	maybe := hostdevsWithInvalidROMEnabled(`<domain><devices><hostdev type="pci"><rom enabled="maybe"></rom></hostdev></devices></domain>`)
	if len(maybe) != 1 || maybe[0].Type != "pci" {
		t.Fatalf("unknown enabled = %+v", maybe)
	}
	mixed := hostdevsWithInvalidROMEnabled(`<domain><devices><hostdev type="pci"><rom enabled="yes"></rom></hostdev><hostdev type="usb"><rom enabled=""></rom></hostdev><hostdev type="scsi"><rom></rom></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "usb" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithInvalidROMEnabled(`<domain><devices><hostdev type="pci" startupPolicy="optional"><rom file="/rom.bin"></rom></hostdev></devices></domain>`) != nil {
		t.Fatal("startup policy or rom file was treated as enabled")
	}
	if hostdevsWithInvalidROMEnabled(`<domain><devices><hostdev type="pci"><source><rom enabled=""></rom></source></hostdev></devices></domain>`) != nil {
		t.Fatal("nested enabled was treated as the device rom")
	}
	if hostdevsWithInvalidROMEnabled(`<domain><devices><interface type="bridge"><rom enabled=""></rom></interface></devices></domain>`) != nil {
		t.Fatal("interface rom was marked as a host device")
	}
	unnamed := hostdevsWithInvalidROMEnabled(`<domain><devices><hostdev><rom enabled=""></rom></hostdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Type != "" {
		t.Fatalf("unnamed host device = %+v", unnamed)
	}
	if hostdevsWithInvalidROMEnabled("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithInvalidROMEnabled("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevROMEnabled(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevROMEnabled": []missingHostdevROMEnabled{{Type: "pci"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevromenabled", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备启动映像", "rom enabled", "不改设备", "data-tip", "没有写明直通设备启动策略", "pci", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevromenabled", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 rom enabled") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备启动映像已写成 yes 或 no，没有填写 enabled，没有直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
