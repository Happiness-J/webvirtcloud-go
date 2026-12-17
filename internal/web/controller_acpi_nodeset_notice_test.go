package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestControllersWithoutACPINodeSet(t *testing.T) {
	if controllersWithoutACPINodeSet(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a controller was marked")
	}
	if controllersWithoutACPINodeSet(`<domain><devices><controller type="usb" index="0"></controller></devices></domain>`) != nil {
		t.Fatal("omitted acpi was marked")
	}
	if controllersWithoutACPINodeSet(`<domain><devices><controller type="usb" index="0"><acpi></acpi></controller></devices></domain>`) != nil {
		t.Fatal("acpi without a nodeset was marked")
	}
	if controllersWithoutACPINodeSet(`<domain><devices><controller type="usb" index="0"><acpi index="0"></acpi></controller></devices></domain>`) != nil {
		t.Fatal("acpi index was treated as a nodeset")
	}
	for _, value := range []string{"0", "1", "0-3", "^2", "0-1,^3", "0,2-4,^8", " 0-1, ^3 "} {
		if controllersWithoutACPINodeSet(`<domain><devices><controller type="usb" index="0"><acpi nodeset="`+value+`"></acpi></controller></devices></domain>`) != nil {
			t.Fatalf("usable acpi nodeset %q was marked", value)
		}
	}
	blank := controllersWithoutACPINodeSet(`<domain><devices><controller type="usb" index="0"><acpi nodeset=""></acpi></controller></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "usb" || blank[0].Index != "0" {
		t.Fatalf("blank nodeset: %+v", blank)
	}
	spaces := controllersWithoutACPINodeSet(`<domain><devices><controller type="scsi" index="1"><acpi nodeset="   "></acpi></controller></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "scsi" || spaces[0].Index != "1" {
		t.Fatalf("whitespace nodeset: %+v", spaces)
	}
	unnamed := controllersWithoutACPINodeSet(`<domain><devices><controller><acpi nodeset=""></acpi></controller></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Type != "" || unnamed[0].Index != "" {
		t.Fatalf("unnamed: %+v", unnamed)
	}
	for _, value := range []string{"0-", "-1", "0--1", "^", "0-1,", ",0", "0,^", "0x10", "1a", "0 1", "node"} {
		got := controllersWithoutACPINodeSet(`<domain><devices><controller type="usb" index="0"><acpi nodeset="` + value + `"></acpi></controller></devices></domain>`)
		if len(got) != 1 || got[0].Type != "usb" || got[0].Index != "0" {
			t.Fatalf("invalid nodeset %q: %+v", value, got)
		}
		if strings.Contains(got[0].Type, value) || strings.Contains(got[0].Index, value) {
			t.Fatalf("result leaked nodeset %q", value)
		}
	}
	mixed := controllersWithoutACPINodeSet(`<domain><devices><controller type="usb" index="0"><acpi index="1" nodeset="0-1"></acpi></controller><controller type="usb" index="1"></controller><controller type="scsi" index="2"><acpi nodeset="bad"></acpi></controller></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "scsi" || mixed[0].Index != "2" {
		t.Fatalf("one invalid nodeset among controllers: %+v", mixed)
	}
	if controllersWithoutACPINodeSet(`<domain><devices><controller type="usb" index="bad"><acpi index="0"></acpi></controller></devices></domain>`) != nil {
		t.Fatal("controller index or acpi index was treated as a nodeset")
	}
	if controllersWithoutACPINodeSet(`<domain><devices><controller type="usb" index="0"><address type="usb" bus=""></address></controller></devices></domain>`) != nil {
		t.Fatal("address detail was treated as an acpi nodeset")
	}
	if controllersWithoutACPINodeSet(`<domain><devices><controller type="usb" index="0"><address type="pci" nodeset=""></address></controller></devices></domain>`) != nil {
		t.Fatal("an address nodeset was treated as an ACPI nodeset")
	}
	if controllersWithoutACPINodeSet(`<domain><devices><hub type="usb"><acpi nodeset=""></acpi></hub></devices></domain>`) != nil {
		t.Fatal("hub acpi nodeset was marked as a controller")
	}
	if controllersWithoutACPINodeSet(`<domain><devices><controller type="usb" index="0"><acpi nodeset="0"><acpi nodeset=""></acpi></acpi></controller></devices></domain>`) != nil {
		t.Fatal("nested acpi was treated as the controller acpi nodeset")
	}
	if controllersWithoutACPINodeSet(`<domain><devices><disk device="disk"><acpi nodeset=""></acpi></disk><controller type="usb" index="0"><acpi index="1"></acpi></controller></devices></domain>`) != nil {
		t.Fatal("disk acpi nodeset was treated as the controller acpi nodeset")
	}
	if controllersWithoutACPINodeSet(`<domain><numatune><memory mode="strict" nodeset="bad"/></numatune><devices><controller type="usb" index="0"><acpi index="0"></acpi></controller></devices></domain>`) != nil {
		t.Fatal("numatune nodeset was treated as the acpi nodeset")
	}
	if controllersWithoutACPINodeSet(`<domain><controller type="usb" index="0"><acpi nodeset=""></acpi></controller></domain>`) != nil {
		t.Fatal("controller outside devices was marked")
	}
	if controllersWithoutACPINodeSet("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if controllersWithoutACPINodeSet("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingControllerACPINodeSet(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingControllerACPINodeSets": []missingControllerACPINodeSet{{Type: "usb", Index: "0"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrolleracpinodeset", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明控制器 ACPI 节点集", "acpi nodeset", "排除项", "不显示节点集", "不改控制器", "data-tip", "没有写明控制器 ACPI 序号", "usb", "未写类型", "0"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, `nodeset="`) || strings.Contains(body, "0-1") || strings.Contains(body, ">bad<") {
		t.Fatal("rendered notice showed a nodeset")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrolleracpinodeset", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些控制器已填写 acpi nodeset") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "控制器 ACPI 节点集已是 CPU 集合，没有填写 nodeset，没有控制器，或这台虚拟机的定义读不到。") {
		t.Fatalf("quiet state: %s", rendered.String())
	}
}
