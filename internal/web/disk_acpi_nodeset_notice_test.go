package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutACPINodeSet(t *testing.T) {
	if disksWithoutACPINodeSet(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a disk was marked")
	}
	if disksWithoutACPINodeSet(`<domain><devices><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("omitted acpi was marked")
	}
	if disksWithoutACPINodeSet(`<domain><devices><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda"/><acpi index="0"></acpi></disk></devices></domain>`) != nil {
		t.Fatal("acpi index was treated as a nodeset")
	}
	for _, value := range []string{"0", "1", "0-3", "^2", "0-1,^3", "0,2-4,^8", " 0-1, ^3 "} {
		if disksWithoutACPINodeSet(`<domain><devices><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda"/><acpi nodeset="`+value+`"></acpi></disk></devices></domain>`) != nil {
			t.Fatalf("usable acpi nodeset %q was marked", value)
		}
	}
	empty := disksWithoutACPINodeSet(`<domain><devices><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda" bus="virtio"/><acpi nodeset=""></acpi></disk></devices></domain>`)
	if len(empty) != 1 || empty[0].Target != "vda" || empty[0].Source != "/images/data.qcow2" {
		t.Fatalf("empty nodeset = %+v", empty)
	}
	blank := disksWithoutACPINodeSet(`<domain><devices><disk type="block" device="disk"><source dev="/dev/sdb"/><target dev="  vdb  "/><acpi nodeset="   "></acpi></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "vdb" || blank[0].Source != "/dev/sdb" {
		t.Fatalf("blank nodeset = %+v", blank)
	}
	named := disksWithoutACPINodeSet(`<domain><devices><disk type="network" device="disk"><source name="pool/vol"/><target dev="vdc"/><acpi nodeset="node"></acpi></disk></devices></domain>`)
	if len(named) != 1 || named[0].Target != "vdc" || named[0].Source != "pool/vol" {
		t.Fatalf("network source = %+v", named)
	}
	missingName := disksWithoutACPINodeSet(`<domain><devices><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda"/><acpi></acpi></disk></devices></domain>`)
	if missingName != nil {
		t.Fatal("acpi without a nodeset attribute was marked")
	}
	for _, value := range []string{"0-", "-1", "0--1", "^", "0-1,", ",0", "0,^", "0x10", "1a", "0 1"} {
		got := disksWithoutACPINodeSet(`<domain><devices><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda"/><acpi nodeset="` + value + `"></acpi></disk></devices></domain>`)
		if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "/images/data.qcow2" {
			t.Fatalf("invalid nodeset %q: %+v", value, got)
		}
		if strings.Contains(got[0].Target, value) || strings.Contains(got[0].Source, value) {
			t.Fatalf("result leaked nodeset %q", value)
		}
	}
	mixed := disksWithoutACPINodeSet(`<domain><devices><disk type="file" device="disk"><source file="/images/ok.qcow2"/><target dev="vda"/><acpi index="0" nodeset="0-1"></acpi></disk><disk type="file" device="disk"><source file="/images/skip.qcow2"/><target dev="vdb"/><acpi index="1"></acpi></disk><disk type="file" device="disk"><source file="/images/bad.qcow2"/><target dev="vdc"/><acpi nodeset="bad"></acpi></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "vdc" || mixed[0].Source != "/images/bad.qcow2" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if strings.Contains(mixed[0].Target, "nodeset") {
		t.Fatal("mixed result leaked nodeset")
	}
	if disksWithoutACPINodeSet(`<domain><devices><disk type="file" device="cdrom"><source file="/images/boot.iso"/><target dev="sda"/><acpi nodeset=""></acpi></disk></devices></domain>`) != nil {
		t.Fatal("optical disk was marked")
	}
	if disksWithoutACPINodeSet(`<domain><devices><disk type="file"><source file="/images/data.qcow2"/><target dev="vda"/><acpi nodeset=""></acpi></disk></devices></domain>`) != nil {
		t.Fatal("disk without a device kind was marked")
	}
	if disksWithoutACPINodeSet(`<domain><devices><disk type="file" device="disk"><source file="/images/ok.qcow2"/><target dev="vda"/><alias name="ua-disk.0"/><acpi index="0"></acpi></disk><interface type="bridge"><acpi nodeset=""></acpi></interface></devices></domain>`) != nil {
		t.Fatal("an interface nodeset, a disk alias, or an ACPI index was treated as a disk ACPI nodeset")
	}
	if disksWithoutACPINodeSet(`<domain><devices><disk type="file" device="disk"><source file="/images/ok.qcow2"/><target dev="vda"/><address type="pci" nodeset=""></address></disk></devices></domain>`) != nil {
		t.Fatal("an address nodeset was treated as an ACPI nodeset")
	}
	if disksWithoutACPINodeSet(`<domain><devices><disk type="file" device="disk"><source><acpi nodeset=""></acpi></source><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("a nested nodeset was treated as the disk ACPI nodeset")
	}
	if disksWithoutACPINodeSet(`<domain><numatune><memory mode="strict" nodeset="bad"/></numatune><devices><disk type="file" device="disk"><source file="/images/ok.qcow2"/><target dev="vda"/><acpi index="0"></acpi></disk></devices></domain>`) != nil {
		t.Fatal("numatune nodeset was treated as the acpi nodeset")
	}
	if disksWithoutACPINodeSet(`<domain><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda"/><acpi nodeset=""></acpi></disk></domain>`) != nil {
		t.Fatal("disk outside devices was marked")
	}
	if disksWithoutACPINodeSet("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if disksWithoutACPINodeSet("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingDiskACPINodeSet(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskACPINodeSets": []missingDiskACPINodeSet{{Target: "vda", Source: "/images/data.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskacpinodeset", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘 ACPI 节点集", "acpi nodeset", "排除项", "不显示节点集", "不改磁盘", "data-tip", "没有写明磁盘 ACPI 序号", "vda", "/images/data.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "nodeset=\"") || strings.Contains(body, "0-1") || strings.Contains(body, ">bad<") {
		t.Fatal("rendered notice showed a nodeset")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskacpinodeset", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些数据盘已填写 acpi nodeset") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "磁盘 ACPI 节点集已是 CPU 集合，没有填写 nodeset，没有数据盘，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
