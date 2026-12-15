package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidACPINodeSet(t *testing.T) {
	if hostdevsWithInvalidACPINodeSet(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	if hostdevsWithInvalidACPINodeSet(`<domain><devices><hostdev mode="subsystem" type="pci" managed="yes" startupPolicy="optional"><acpi index="0"></acpi></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted acpi nodeset was marked")
	}
	if hostdevsWithInvalidACPINodeSet(`<domain><devices><hostdev type="pci"><rom enabled="yes" bar="on" file="/rom.bin"></rom></hostdev></devices></domain>`) != nil {
		t.Fatal("hostdev without acpi was marked")
	}
	for _, value := range []string{"0", "1", "0-3", "^2", "0-1,^3", "0,2-4,^8", " 0-1, ^3 "} {
		if hostdevsWithInvalidACPINodeSet(`<domain><devices><hostdev type="usb"><acpi nodeset="`+value+`"></acpi></hostdev></devices></domain>`) != nil {
			t.Fatalf("usable acpi nodeset %q was marked", value)
		}
	}
	empty := hostdevsWithInvalidACPINodeSet(`<domain><devices><hostdev type="pci"><acpi nodeset=""></acpi></hostdev></devices></domain>`)
	if len(empty) != 1 || empty[0].Type != "pci" {
		t.Fatalf("empty nodeset: %+v", empty)
	}
	blank := hostdevsWithInvalidACPINodeSet(`<domain><devices><hostdev type="usb"><acpi nodeset="   "></acpi></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "usb" {
		t.Fatalf("blank nodeset: %+v", blank)
	}
	for _, value := range []string{"node", "0-", "-1", "0--1", "^", "0-1,", ",0", "0,^", "0x10", "1a", "0 1"} {
		got := hostdevsWithInvalidACPINodeSet(`<domain><devices><hostdev type="scsi"><acpi nodeset="` + value + `"></acpi></hostdev></devices></domain>`)
		if len(got) != 1 || got[0].Type != "scsi" {
			t.Fatalf("invalid nodeset %q: %+v", value, got)
		}
		if strings.Contains(got[0].Type, value) {
			t.Fatalf("type leaked nodeset %q", value)
		}
	}
	unnamed := hostdevsWithInvalidACPINodeSet(`<domain><devices><hostdev><acpi nodeset=""></acpi></hostdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Type != "" {
		t.Fatalf("unnamed host device: %+v", unnamed)
	}
	mixed := hostdevsWithInvalidACPINodeSet(`<domain><devices><hostdev type="pci"><acpi index="0" nodeset="0-1"></acpi></hostdev><hostdev type="usb" startupPolicy="optional"><acpi index="1"></acpi></hostdev><hostdev type="scsi"><acpi nodeset="bad"></acpi></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "scsi" {
		t.Fatalf("one invalid nodeset among devices: %+v", mixed)
	}
	if strings.Contains(mixed[0].Type, "bad") {
		t.Fatal("mixed result leaked nodeset")
	}
	if hostdevsWithInvalidACPINodeSet(`<domain><devices><redirdev type="tcp" bus="usb"><acpi nodeset=""></acpi></redirdev><interface type="bridge"><acpi nodeset=""></acpi></interface></devices></domain>`) != nil {
		t.Fatal("another device acpi nodeset was marked as a host device")
	}
	if hostdevsWithInvalidACPINodeSet(`<domain><devices><hostdev type="pci"><source><acpi nodeset=""></acpi></source></hostdev></devices></domain>`) != nil {
		t.Fatal("nested nodeset was treated as the device acpi nodeset")
	}
	if hostdevsWithInvalidACPINodeSet(`<domain><devices><hostdev type="pci"><address type="pci" nodeset=""></address></hostdev></devices></domain>`) != nil {
		t.Fatal("address nodeset was treated as the acpi nodeset")
	}
	if hostdevsWithInvalidACPINodeSet(`<domain><numatune><memory mode="strict" nodeset="bad"/></numatune><devices><hostdev type="pci"><acpi index="0"></acpi></hostdev></devices></domain>`) != nil {
		t.Fatal("numatune nodeset was treated as the acpi nodeset")
	}
	if hostdevsWithInvalidACPINodeSet("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithInvalidACPINodeSet("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevACPINodeSet(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevACPINodeSets": []missingHostdevACPINodeSet{{Type: "pci"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevacpinodeset", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备 ACPI 节点集", "acpi nodeset", "排除项", "不改设备", "不显示节点集", "data-tip", "没有写明直通设备 ACPI 序号", "pci", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "bad") || strings.Contains(body, "0-1") {
		t.Fatal("rendered notice showed a nodeset")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevacpinodeset", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 acpi nodeset") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备 ACPI 节点集已是 CPU 集合，没有填写 nodeset，没有直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
