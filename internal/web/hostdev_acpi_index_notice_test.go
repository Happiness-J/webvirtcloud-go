package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidACPIIndex(t *testing.T) {
	if hostdevsWithInvalidACPIIndex(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	if hostdevsWithInvalidACPIIndex(`<domain><devices><hostdev mode="subsystem" type="pci" managed="yes" startupPolicy="optional"></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted acpi index was marked")
	}
	if hostdevsWithInvalidACPIIndex(`<domain><devices><hostdev type="pci"><acpi nodeset="0-1"></acpi></hostdev></devices></domain>`) != nil {
		t.Fatal("acpi without index was marked")
	}
	for _, value := range []string{"0", "1", "128", " 2 "} {
		if hostdevsWithInvalidACPIIndex(`<domain><devices><hostdev type="usb"><acpi index="`+value+`"></acpi></hostdev></devices></domain>`) != nil {
			t.Fatalf("usable acpi index %q was marked", value)
		}
	}
	empty := hostdevsWithInvalidACPIIndex(`<domain><devices><hostdev type="pci"><acpi index=""></acpi></hostdev></devices></domain>`)
	if len(empty) != 1 || empty[0].Type != "pci" {
		t.Fatalf("empty index: %+v", empty)
	}
	blank := hostdevsWithInvalidACPIIndex(`<domain><devices><hostdev type="usb"><acpi index="   "></acpi></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "usb" {
		t.Fatalf("blank index: %+v", blank)
	}
	for _, value := range []string{"+1", "-1", "1.5", "0x10", "1a"} {
		got := hostdevsWithInvalidACPIIndex(`<domain><devices><hostdev type="scsi"><acpi index="` + value + `"></acpi></hostdev></devices></domain>`)
		if len(got) != 1 || got[0].Type != "scsi" {
			t.Fatalf("invalid index %q: %+v", value, got)
		}
		if strings.Contains(got[0].Type, value) {
			t.Fatalf("type leaked index %q", value)
		}
	}
	unnamed := hostdevsWithInvalidACPIIndex(`<domain><devices><hostdev><acpi index=""></acpi></hostdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Type != "" {
		t.Fatalf("unnamed host device: %+v", unnamed)
	}
	mixed := hostdevsWithInvalidACPIIndex(`<domain><devices><hostdev type="pci"><acpi index="0"></acpi></hostdev><hostdev type="usb" startupPolicy="optional"><rom enabled="yes"></rom></hostdev><hostdev type="scsi"><acpi index="no"></acpi></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "scsi" {
		t.Fatalf("one invalid index among devices: %+v", mixed)
	}
	if strings.Contains(mixed[0].Type, "no") {
		t.Fatal("mixed result leaked index")
	}
	if hostdevsWithInvalidACPIIndex(`<domain><devices><redirdev type="tcp" bus="usb"><acpi index=""></acpi></redirdev><interface type="bridge"><acpi index=""></acpi></interface></devices></domain>`) != nil {
		t.Fatal("another device acpi index was marked as a host device")
	}
	if hostdevsWithInvalidACPIIndex(`<domain><devices><hostdev type="pci"><source><acpi index=""></acpi></source></hostdev></devices></domain>`) != nil {
		t.Fatal("nested index was treated as the device acpi index")
	}
	if hostdevsWithInvalidACPIIndex(`<domain><devices><hostdev type="pci"><address type="pci" index=""></address></hostdev></devices></domain>`) != nil {
		t.Fatal("address index was treated as the acpi index")
	}
	if hostdevsWithInvalidACPIIndex("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithInvalidACPIIndex("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevACPIIndex(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevACPIIndexes": []missingHostdevACPIIndex{{Type: "pci"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevacpiindex", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备 ACPI 序号", "acpi index", "非负整数", "不改设备", "data-tip", "没有写明直通设备启动策略", "pci", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "no") || strings.Contains(body, "-1") {
		t.Fatal("rendered notice showed an index")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevacpiindex", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 acpi index") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备 ACPI 序号已是非负整数，没有填写 index，没有直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
