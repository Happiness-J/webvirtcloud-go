package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestSmartcardsWithoutACPINodeSet(t *testing.T) {
	if smartcardsWithoutACPINodeSet(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a smartcard was marked")
	}
	if smartcardsWithoutACPINodeSet(`<domain><devices><smartcard mode="host"><acpi index="0"></acpi></smartcard></devices></domain>`) != nil {
		t.Fatal("omitted acpi nodeset was marked")
	}
	for _, value := range []string{"0", "1-3", "0-1,^2", "0,2,4", " 0-1, ^3 "} {
		if smartcardsWithoutACPINodeSet(`<domain><devices><smartcard mode="host"><acpi nodeset="`+value+`"></acpi></smartcard></devices></domain>`) != nil {
			t.Fatalf("usable acpi nodeset %q was marked", value)
		}
	}
	blank := smartcardsWithoutACPINodeSet(`<domain><devices><smartcard mode="host"><acpi nodeset=""></acpi></smartcard></devices></domain>`)
	if len(blank) != 1 || blank[0].Mode != "host" {
		t.Fatalf("blank acpi nodeset = %+v", blank)
	}
	spaces := smartcardsWithoutACPINodeSet(`<domain><devices><smartcard mode=" passthrough "><acpi nodeset="  "></acpi></smartcard></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Mode != "passthrough" {
		t.Fatalf("space-only nodeset = %+v", spaces)
	}
	for _, value := range []string{"bad", "0-", "-1", "0--1", "^", "0-1,node", "1.5"} {
		got := smartcardsWithoutACPINodeSet(`<domain><devices><smartcard mode="host"><acpi nodeset="` + value + `"></acpi></smartcard></devices></domain>`)
		if len(got) != 1 || got[0].Mode != "host" {
			t.Fatalf("unusable nodeset %q = %+v", value, got)
		}
	}
	unnamed := smartcardsWithoutACPINodeSet(`<domain><devices><smartcard><acpi nodeset=""></acpi></smartcard></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Mode != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := smartcardsWithoutACPINodeSet(`<domain><devices><smartcard mode="host"><acpi index="0" nodeset="0-1"></acpi></smartcard><smartcard mode="passthrough"><acpi nodeset=""></acpi></smartcard><smartcard mode="host"></smartcard></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Mode != "passthrough" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if smartcardsWithoutACPINodeSet(`<domain><devices><smartcard mode="host"><acpi index="bad"></acpi></smartcard></devices></domain>`) != nil {
		t.Fatal("acpi index was treated as a nodeset")
	}
	if smartcardsWithoutACPINodeSet(`<domain><devices><smartcard mode="host"><source><acpi nodeset=""></acpi></source></smartcard></devices></domain>`) != nil {
		t.Fatal("nested nodeset was marked")
	}
	if smartcardsWithoutACPINodeSet(`<domain><devices><rng model="virtio"><acpi nodeset=""></acpi></rng></devices></domain>`) != nil {
		t.Fatal("another device was marked as a smartcard")
	}
	if smartcardsWithoutACPINodeSet(`<domain><smartcard mode="host"><acpi nodeset=""></acpi></smartcard></domain>`) != nil {
		t.Fatal("smartcard outside devices was marked")
	}
	if smartcardsWithoutACPINodeSet("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if smartcardsWithoutACPINodeSet("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingSmartcardACPINodeSet(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingSmartcardACPINodeSets": []missingSmartcardACPINodeSet{{Mode: "host"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsmartcardacpinodeset", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明智能卡 ACPI 节点集", "acpi nodeset", "CPU 集合", "不改设备", "data-tip", "没有写明智能卡 ACPI 序号", "host", "未写模式", "不显示节点集"} {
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
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsmartcardacpinodeset", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些智能卡已填写 acpi nodeset") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "智能卡 ACPI 节点集已是 CPU 集合，没有填写 nodeset，没有智能卡，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
