package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRNGsWithoutACPINodeSet(t *testing.T) {
	if rngsWithoutACPINodeSet(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an rng was marked")
	}
	if rngsWithoutACPINodeSet(`<domain><devices><rng model="virtio"><acpi index="0"></acpi></rng></devices></domain>`) != nil {
		t.Fatal("omitted acpi nodeset was marked")
	}
	for _, value := range []string{"0", "1-3", "0-1,^2", "0,2,4", " 0-1, ^3 "} {
		if rngsWithoutACPINodeSet(`<domain><devices><rng model="virtio"><acpi nodeset="`+value+`"></acpi></rng></devices></domain>`) != nil {
			t.Fatalf("usable acpi nodeset %q was marked", value)
		}
	}
	blank := rngsWithoutACPINodeSet(`<domain><devices><rng model="virtio"><acpi nodeset=""></acpi></rng></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio" {
		t.Fatalf("blank acpi nodeset = %+v", blank)
	}
	spaces := rngsWithoutACPINodeSet(`<domain><devices><rng model=" virtio "><acpi nodeset="  "></acpi></rng></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "virtio" {
		t.Fatalf("space-only nodeset = %+v", spaces)
	}
	for _, value := range []string{"bad", "0-", "-1", "0--1", "^", "0-1,node", "1.5"} {
		got := rngsWithoutACPINodeSet(`<domain><devices><rng model="virtio"><acpi nodeset="` + value + `"></acpi></rng></devices></domain>`)
		if len(got) != 1 || got[0].Model != "virtio" {
			t.Fatalf("unusable nodeset %q = %+v", value, got)
		}
	}
	unnamed := rngsWithoutACPINodeSet(`<domain><devices><rng><acpi nodeset=""></acpi></rng></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := rngsWithoutACPINodeSet(`<domain><devices><rng model="virtio"><acpi index="0" nodeset="0-1"></acpi></rng><rng model="virtio-non-transitional"><acpi nodeset=""></acpi></rng><rng model="virtio"></rng></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "virtio-non-transitional" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if rngsWithoutACPINodeSet(`<domain><devices><rng model="virtio"><acpi index="bad"></acpi></rng></devices></domain>`) != nil {
		t.Fatal("acpi index was treated as a nodeset")
	}
	if rngsWithoutACPINodeSet(`<domain><devices><rng model="virtio"><backend model="random"><acpi nodeset=""></acpi></backend></rng></devices></domain>`) != nil {
		t.Fatal("nested nodeset was marked")
	}
	if rngsWithoutACPINodeSet(`<domain><devices><shmem name="extra"><acpi nodeset=""></acpi></shmem></devices></domain>`) != nil {
		t.Fatal("another device was marked as an rng")
	}
	if rngsWithoutACPINodeSet(`<domain><rng model="virtio"><acpi nodeset=""></acpi></rng></domain>`) != nil {
		t.Fatal("rng outside devices was marked")
	}
	if rngsWithoutACPINodeSet("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if rngsWithoutACPINodeSet("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingRNGACPINodeSet(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRNGACPINodeSets": []missingRNGACPINodeSet{{Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingrngacpinodeset", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明随机数设备 ACPI 节点集", "acpi nodeset", "CPU 集合", "不改设备", "data-tip", "没有写明随机数设备 ACPI 序号", "virtio", "未写型号", "不显示节点集"} {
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
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingrngacpinodeset", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些随机数设备已填写 acpi nodeset") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "随机数设备 ACPI 节点集已是 CPU 集合，没有填写 nodeset，没有随机数设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
