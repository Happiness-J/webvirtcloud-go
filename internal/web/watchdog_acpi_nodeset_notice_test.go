package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestWatchdogsWithoutACPINodeSet(t *testing.T) {
	if watchdogsWithoutACPINodeSet(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a watchdog was marked")
	}
	if watchdogsWithoutACPINodeSet(`<domain><devices><watchdog model="i6300esb"><acpi index="0"></acpi></watchdog></devices></domain>`) != nil {
		t.Fatal("omitted acpi nodeset was marked")
	}
	for _, value := range []string{"0", "1-3", "0-1,^2", "0,2,4", " 0-1, ^3 "} {
		if watchdogsWithoutACPINodeSet(`<domain><devices><watchdog model="i6300esb"><acpi nodeset="`+value+`"></acpi></watchdog></devices></domain>`) != nil {
			t.Fatalf("usable acpi nodeset %q was marked", value)
		}
	}
	blank := watchdogsWithoutACPINodeSet(`<domain><devices><watchdog model="i6300esb"><acpi nodeset=""></acpi></watchdog></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "i6300esb" {
		t.Fatalf("blank acpi nodeset = %+v", blank)
	}
	spaces := watchdogsWithoutACPINodeSet(`<domain><devices><watchdog model="ib700"><acpi nodeset="  "></acpi></watchdog></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "ib700" {
		t.Fatalf("space-only nodeset = %+v", spaces)
	}
	for _, value := range []string{"bad", "0-", "-1", "0--1", "^", "0-1,node", "1.5"} {
		got := watchdogsWithoutACPINodeSet(`<domain><devices><watchdog model="i6300esb"><acpi nodeset="` + value + `"></acpi></watchdog></devices></domain>`)
		if len(got) != 1 || got[0].Model != "i6300esb" {
			t.Fatalf("unusable nodeset %q = %+v", value, got)
		}
		if strings.Contains(got[0].Model, value) {
			t.Fatalf("model leaked nodeset %q", value)
		}
	}
	unnamed := watchdogsWithoutACPINodeSet(`<domain><devices><watchdog><acpi nodeset=""></acpi></watchdog></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := watchdogsWithoutACPINodeSet(`<domain><devices><watchdog model="i6300esb"><acpi index="0" nodeset="0-1"></acpi></watchdog><watchdog model="ib700"><acpi nodeset=""></acpi></watchdog><watchdog model="itco"></watchdog></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "ib700" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if watchdogsWithoutACPINodeSet(`<domain><devices><watchdog model="i6300esb"><acpi index="bad"></acpi></watchdog></devices></domain>`) != nil {
		t.Fatal("acpi index was treated as a nodeset")
	}
	if watchdogsWithoutACPINodeSet(`<domain><devices><watchdog model="i6300esb"><alias name="wd1"><acpi nodeset=""></acpi></alias></watchdog></devices></domain>`) != nil {
		t.Fatal("nested nodeset was marked")
	}
	if watchdogsWithoutACPINodeSet(`<domain><devices><watchdog model="i6300esb"><alias name="wd1"></alias></watchdog></devices></domain>`) != nil {
		t.Fatal("alias was treated as a nodeset")
	}
	if watchdogsWithoutACPINodeSet(`<domain><devices><rng model="virtio"><acpi nodeset=""></acpi></rng></devices></domain>`) != nil {
		t.Fatal("another device was marked as a watchdog")
	}
	if watchdogsWithoutACPINodeSet(`<domain><watchdog model="i6300esb"><acpi nodeset=""></acpi></watchdog></domain>`) != nil {
		t.Fatal("watchdog outside devices was marked")
	}
	if watchdogsWithoutACPINodeSet("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if watchdogsWithoutACPINodeSet("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingWatchdogACPINodeSet(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingWatchdogACPINodeSets": []missingWatchdogACPINodeSet{{Model: "i6300esb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingwatchdogacpinodeset", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明看门狗 ACPI 节点集", "acpi nodeset", "CPU 集合", "不改看门狗", "data-tip", "没有写明看门狗 ACPI 序号", "i6300esb", "未写型号", "不显示节点集"} {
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
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingwatchdogacpinodeset", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些看门狗已填写 acpi nodeset") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "看门狗 ACPI 节点集已是 CPU 集合，没有填写 nodeset，没有看门狗，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
