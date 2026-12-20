package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestSoundsWithoutACPINodeSet(t *testing.T) {
	if soundsWithoutACPINodeSet(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a sound device was marked")
	}
	if soundsWithoutACPINodeSet(`<domain><devices><sound model="ich9"><acpi index="0"></acpi></sound></devices></domain>`) != nil {
		t.Fatal("omitted acpi nodeset was marked")
	}
	for _, value := range []string{"0", "1-3", "0-1,^2", "0,2,4", " 0-1, ^3 "} {
		if soundsWithoutACPINodeSet(`<domain><devices><sound model="ich9"><acpi nodeset="`+value+`"></acpi></sound></devices></domain>`) != nil {
			t.Fatalf("usable acpi nodeset %q was marked", value)
		}
	}
	blank := soundsWithoutACPINodeSet(`<domain><devices><sound model="ich9"><acpi nodeset=""></acpi></sound></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "ich9" {
		t.Fatalf("blank acpi nodeset = %+v", blank)
	}
	spaces := soundsWithoutACPINodeSet(`<domain><devices><sound model="ac97"><acpi nodeset="  "></acpi></sound></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "ac97" {
		t.Fatalf("space-only nodeset = %+v", spaces)
	}
	for _, value := range []string{"bad", "0-", "-1", "0--1", "^", "0-1,node", "1.5"} {
		got := soundsWithoutACPINodeSet(`<domain><devices><sound model="ich9"><acpi nodeset="` + value + `"></acpi></sound></devices></domain>`)
		if len(got) != 1 || got[0].Model != "ich9" {
			t.Fatalf("unusable nodeset %q = %+v", value, got)
		}
	}
	unnamed := soundsWithoutACPINodeSet(`<domain><devices><sound><acpi nodeset=""></acpi></sound></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed sound = %+v", unnamed)
	}
	mixed := soundsWithoutACPINodeSet(`<domain><devices><sound model="ich9"><acpi index="0" nodeset="0-1"></acpi></sound><sound model="ac97"><acpi nodeset=""></acpi></sound><sound model="virtio"></sound></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "ac97" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if soundsWithoutACPINodeSet(`<domain><devices><sound model="ich9"><acpi index="bad"></acpi></sound></devices></domain>`) != nil {
		t.Fatal("acpi index was treated as a nodeset")
	}
	if soundsWithoutACPINodeSet(`<domain><devices><sound model="ich9"><codec type="duplex"><acpi nodeset=""></acpi></codec></sound></devices></domain>`) != nil {
		t.Fatal("nested nodeset was treated as the sound acpi nodeset")
	}
	if soundsWithoutACPINodeSet(`<domain><devices><memballoon model="virtio"><acpi nodeset=""></acpi></memballoon></devices></domain>`) != nil {
		t.Fatal("balloon was marked as a sound device")
	}
	if soundsWithoutACPINodeSet(`<domain><sound model="ich9"><acpi nodeset=""></acpi></sound></domain>`) != nil {
		t.Fatal("sound outside devices was marked")
	}
	if soundsWithoutACPINodeSet("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if soundsWithoutACPINodeSet("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingSoundACPINodeSet(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingSoundACPINodeSets": []missingSoundACPINodeSet{{Model: "ich9"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsoundacpinodeset", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明声卡 ACPI 节点集", "acpi nodeset", "CPU 集合", "不改声卡", "data-tip", "没有写明声卡 ACPI 序号", "ich9", "未写型号", "不显示节点集"} {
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
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsoundacpinodeset", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些声卡已填写 acpi nodeset") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "声卡 ACPI 节点集已是 CPU 集合，没有填写 nodeset，没有声卡，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
