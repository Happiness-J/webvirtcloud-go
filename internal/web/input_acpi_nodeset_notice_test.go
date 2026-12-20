package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInputsWithoutACPINodeSet(t *testing.T) {
	if inputsWithoutACPINodeSet(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an input device was marked")
	}
	if inputsWithoutACPINodeSet(`<domain><devices><input type="tablet"><acpi index="0"></acpi></input></devices></domain>`) != nil {
		t.Fatal("omitted acpi nodeset was marked")
	}
	for _, value := range []string{"0", "1-3", "0-1,^2", "0,2,4", " 0-1, ^3 "} {
		if inputsWithoutACPINodeSet(`<domain><devices><input type="mouse"><acpi nodeset="`+value+`"></acpi></input></devices></domain>`) != nil {
			t.Fatalf("usable acpi nodeset %q was marked", value)
		}
	}
	blank := inputsWithoutACPINodeSet(`<domain><devices><input type="tablet"><acpi nodeset=""></acpi></input></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "tablet" {
		t.Fatalf("blank acpi nodeset = %+v", blank)
	}
	spaces := inputsWithoutACPINodeSet(`<domain><devices><input type="keyboard"><acpi nodeset="  "></acpi></input></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "keyboard" {
		t.Fatalf("space-only nodeset = %+v", spaces)
	}
	for _, value := range []string{"bad", "0-", "-1", "0--1", "^", "0-1,node", "1.5"} {
		got := inputsWithoutACPINodeSet(`<domain><devices><input type="tablet"><acpi nodeset="` + value + `"></acpi></input></devices></domain>`)
		if len(got) != 1 || got[0].Type != "tablet" {
			t.Fatalf("unusable nodeset %q = %+v", value, got)
		}
		if strings.Contains(got[0].Type, value) {
			t.Fatalf("type leaked nodeset %q", value)
		}
	}
	unnamed := inputsWithoutACPINodeSet(`<domain><devices><input><acpi nodeset=""></acpi></input></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Type != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := inputsWithoutACPINodeSet(`<domain><devices><input type="tablet"><acpi index="0" nodeset="0-1"></acpi></input><input type="mouse"><acpi nodeset=""></acpi></input><input type="keyboard"></input></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "mouse" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if inputsWithoutACPINodeSet(`<domain><devices><input type="tablet"><acpi index="bad"></acpi></input></devices></domain>`) != nil {
		t.Fatal("acpi index was treated as a nodeset")
	}
	if inputsWithoutACPINodeSet(`<domain><devices><input type="tablet"><alias name="input0"><acpi nodeset=""></acpi></alias></input></devices></domain>`) != nil {
		t.Fatal("nested nodeset was marked")
	}
	if inputsWithoutACPINodeSet(`<domain><devices><input type="tablet"><alias name="input0"></alias></input></devices></domain>`) != nil {
		t.Fatal("alias was treated as a nodeset")
	}
	if inputsWithoutACPINodeSet(`<domain><devices><watchdog model="i6300esb"><acpi nodeset=""></acpi></watchdog></devices></domain>`) != nil {
		t.Fatal("another device was marked as an input")
	}
	if inputsWithoutACPINodeSet(`<domain><input type="tablet"><acpi nodeset=""></acpi></input></domain>`) != nil {
		t.Fatal("input outside devices was marked")
	}
	if inputsWithoutACPINodeSet("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if inputsWithoutACPINodeSet("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingInputACPINodeSet(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingInputACPINodeSets": []missingInputACPINodeSet{{Type: "tablet"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinginputacpinodeset", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明输入设备 ACPI 节点集", "acpi nodeset", "CPU 集合", "不改设备", "data-tip", "没有写明输入设备 ACPI 序号", "tablet", "未写类型", "不显示节点集"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"nodeset=\"", "0-1,node", "1.5"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a nodeset via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinginputacpinodeset", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些输入设备已填写 acpi nodeset") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "输入设备 ACPI 节点集已是 CPU 集合，没有填写 nodeset，没有输入设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
