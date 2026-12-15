package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidROMFile(t *testing.T) {
	if hostdevsWithInvalidROMFile(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	if hostdevsWithInvalidROMFile(`<domain><devices><hostdev mode="subsystem" type="pci" managed="yes"></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted rom was marked")
	}
	if hostdevsWithInvalidROMFile(`<domain><devices><hostdev type="pci"><rom enabled="yes" bar="on"></rom></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted file was marked")
	}
	if hostdevsWithInvalidROMFile(`<domain><devices><hostdev type="pci"><rom file="/usr/share/qemu/rom-bin"></rom></hostdev></devices></domain>`) != nil {
		t.Fatal("absolute file was marked")
	}
	blank := hostdevsWithInvalidROMFile(`<domain><devices><hostdev type="usb"><rom file=""></rom></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "usb" {
		t.Fatalf("blank file = %+v", blank)
	}
	relative := hostdevsWithInvalidROMFile(`<domain><devices><hostdev type="pci"><rom file="relative-rom"></rom></hostdev></devices></domain>`)
	if len(relative) != 1 || relative[0].Type != "pci" {
		t.Fatalf("relative file = %+v", relative)
	}
	spaces := hostdevsWithInvalidROMFile(`<domain><devices><hostdev type="scsi"><rom file="  "></rom></hostdev></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "scsi" {
		t.Fatalf("space-only file = %+v", spaces)
	}
	padded := hostdevsWithInvalidROMFile(`<domain><devices><hostdev type="pci"><rom file=" /rom.bin "></rom></hostdev></devices></domain>`)
	if len(padded) != 1 || padded[0].Type != "pci" {
		t.Fatalf("padded file = %+v", padded)
	}
	mixed := hostdevsWithInvalidROMFile(`<domain><devices><hostdev type="pci"><rom file="/rom.bin"></rom></hostdev><hostdev type="usb"><rom file=""></rom></hostdev><hostdev type="scsi"><rom></rom></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "usb" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithInvalidROMFile(`<domain><devices><hostdev type="pci" startupPolicy="optional"><rom enabled="no" bar="off"></rom></hostdev></devices></domain>`) != nil {
		t.Fatal("startup policy, enabled, or bar was treated as file")
	}
	if hostdevsWithInvalidROMFile(`<domain><devices><hostdev type="pci"><source><rom file=""></rom></source></hostdev></devices></domain>`) != nil {
		t.Fatal("nested file was treated as the device rom")
	}
	if hostdevsWithInvalidROMFile(`<domain><devices><interface type="bridge"><rom file=""></rom></interface></devices></domain>`) != nil {
		t.Fatal("interface rom was marked as a host device")
	}
	unnamed := hostdevsWithInvalidROMFile(`<domain><devices><hostdev><rom file="relative.bin"></rom></hostdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Type != "" {
		t.Fatalf("unnamed host device = %+v", unnamed)
	}
	if hostdevsWithInvalidROMFile("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithInvalidROMFile("  ") != nil {
		t.Fatal("blank definition was marked")
	}
	marked := hostdevsWithInvalidROMFile(`<domain><devices><hostdev type="pci"><rom file="/usr/share/qemu/good-rom"></rom></hostdev><hostdev type="usb"><rom file="relative-rom"></rom></hostdev></devices></domain>`)
	if len(marked) != 1 || marked[0].Type != "usb" {
		t.Fatalf("only the relative file should be marked: %+v", marked)
	}
}

func TestVMDetailRendersMissingHostdevROMFile(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevROMFile": []missingHostdevROMFile{{Type: "pci"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevromfile", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备启动映像文件", "rom file", "不改设备", "data-tip", "没有写明直通设备启动映像基址", "pci", "未写类型", "不显示路径"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevromfile", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 rom file") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备启动映像文件已是绝对路径，没有填写 file，没有直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
