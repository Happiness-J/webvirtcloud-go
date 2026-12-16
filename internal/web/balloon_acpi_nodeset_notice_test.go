package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestBalloonsWithoutACPINodeSet(t *testing.T) {
	if balloonsWithoutACPINodeSet(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory balloon was marked")
	}
	if balloonsWithoutACPINodeSet(`<domain><devices><memballoon model="virtio"><acpi index="0"></acpi></memballoon></devices></domain>`) != nil {
		t.Fatal("omitted acpi nodeset was marked")
	}
	for _, value := range []string{"0", "1-3", "0-1,^2", "0,2,4", " 0-1, ^3 "} {
		if balloonsWithoutACPINodeSet(`<domain><devices><memballoon model="virtio"><acpi nodeset="`+value+`"></acpi></memballoon></devices></domain>`) != nil {
			t.Fatalf("usable acpi nodeset %q was marked", value)
		}
	}
	blank := balloonsWithoutACPINodeSet(`<domain><devices><memballoon model="virtio"><acpi nodeset=""></acpi></memballoon></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio" {
		t.Fatalf("blank acpi nodeset = %+v", blank)
	}
	spaces := balloonsWithoutACPINodeSet(`<domain><devices><memballoon model="xen"><acpi nodeset="  "></acpi></memballoon></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "xen" {
		t.Fatalf("space-only nodeset = %+v", spaces)
	}
	for _, value := range []string{"bad", "0-", "-1", "0--1", "^", "0-1,node", "1.5"} {
		got := balloonsWithoutACPINodeSet(`<domain><devices><memballoon model="virtio"><acpi nodeset="` + value + `"></acpi></memballoon></devices></domain>`)
		if len(got) != 1 || got[0].Model != "virtio" {
			t.Fatalf("unusable nodeset %q = %+v", value, got)
		}
	}
	unnamed := balloonsWithoutACPINodeSet(`<domain><devices><memballoon><acpi nodeset=""></acpi></memballoon></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed balloon = %+v", unnamed)
	}
	mixed := balloonsWithoutACPINodeSet(`<domain><devices><memballoon model="virtio"><acpi index="0" nodeset="0-1"></acpi></memballoon><memballoon model="xen"><acpi nodeset=""></acpi></memballoon><memballoon model="none"></memballoon></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "xen" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if balloonsWithoutACPINodeSet(`<domain><devices><memballoon model="virtio"><acpi index="bad"></acpi></memballoon></devices></domain>`) != nil {
		t.Fatal("acpi index was treated as a nodeset")
	}
	if balloonsWithoutACPINodeSet(`<domain><devices><memballoon model="virtio"><stats period="10"><acpi nodeset=""></acpi></stats></memballoon></devices></domain>`) != nil {
		t.Fatal("nested nodeset was treated as the balloon acpi nodeset")
	}
	if balloonsWithoutACPINodeSet(`<domain><devices><vsock model="virtio"><acpi nodeset=""></acpi></vsock></devices></domain>`) != nil {
		t.Fatal("vsock was marked as a balloon")
	}
	if balloonsWithoutACPINodeSet(`<domain><memballoon model="virtio"><acpi nodeset=""></acpi></memballoon></domain>`) != nil {
		t.Fatal("balloon outside devices was marked")
	}
	if balloonsWithoutACPINodeSet("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if balloonsWithoutACPINodeSet("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingBalloonACPINodeSet(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingBalloonACPINodeSets": []missingBalloonACPINodeSet{{Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingballoonacpinodeset", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存气球 ACPI 节点集", "acpi nodeset", "CPU 集合", "不改气球", "data-tip", "没有写明内存气球 ACPI 序号", "virtio", "未写型号", "不显示节点集"} {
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
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingballoonacpinodeset", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些内存气球已填写 acpi nodeset") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存气球 ACPI 节点集已是 CPU 集合，没有填写 nodeset，没有内存气球元素，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
