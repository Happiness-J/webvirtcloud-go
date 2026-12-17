package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutACPIIndex(t *testing.T) {
	if disksWithoutACPIIndex(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a disk was marked")
	}
	if disksWithoutACPIIndex(`<domain><devices><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("omitted acpi was marked")
	}
	if disksWithoutACPIIndex(`<domain><devices><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda"/><acpi nodeset="0-1"></acpi></disk></devices></domain>`) != nil {
		t.Fatal("acpi nodeset was treated as an index")
	}
	for _, value := range []string{"0", "12", "  7  "} {
		if disksWithoutACPIIndex(`<domain><devices><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda"/><acpi index="`+value+`"></acpi></disk></devices></domain>`) != nil {
			t.Fatalf("valid index %q was marked", value)
		}
	}
	empty := disksWithoutACPIIndex(`<domain><devices><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda" bus="virtio"/><acpi index=""></acpi></disk></devices></domain>`)
	if len(empty) != 1 || empty[0].Target != "vda" || empty[0].Source != "/images/data.qcow2" {
		t.Fatalf("empty index = %+v", empty)
	}
	blank := disksWithoutACPIIndex(`<domain><devices><disk type="block" device="disk"><source dev="/dev/sdb"/><target dev="  vdb  "/><acpi index="   "></acpi></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "vdb" || blank[0].Source != "/dev/sdb" {
		t.Fatalf("blank index = %+v", blank)
	}
	named := disksWithoutACPIIndex(`<domain><devices><disk type="network" device="disk"><source name="pool/vol"/><target dev="vdc"/><acpi index="no"></acpi></disk></devices></domain>`)
	if len(named) != 1 || named[0].Target != "vdc" || named[0].Source != "pool/vol" {
		t.Fatalf("network source = %+v", named)
	}
	missingName := disksWithoutACPIIndex(`<domain><devices><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda"/><acpi></acpi></disk></devices></domain>`)
	if missingName != nil {
		t.Fatal("acpi without an index attribute was marked")
	}
	for _, value := range []string{"-1", "1.5", "0x10", "1 2", "+3"} {
		got := disksWithoutACPIIndex(`<domain><devices><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda"/><acpi index="` + value + `"></acpi></disk></devices></domain>`)
		if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "/images/data.qcow2" {
			t.Fatalf("index %q = %+v", value, got)
		}
		if strings.Contains(got[0].Target, value) || strings.Contains(got[0].Source, strings.TrimSpace(value)) {
			t.Fatalf("label leaked index %q", value)
		}
	}
	unnamed := disksWithoutACPIIndex(`<domain><devices><disk device="disk"><acpi index=""></acpi></disk></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Target != "" || unnamed[0].Source != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	early := disksWithoutACPIIndex(`<domain><devices><disk type="file" device="disk"><acpi index="bad"/><source file="/images/late.qcow2"/><target dev="vdd"/></disk></devices></domain>`)
	if len(early) != 1 || early[0].Target != "vdd" || early[0].Source != "/images/late.qcow2" {
		t.Fatalf("acpi before target = %+v", early)
	}
	mixed := disksWithoutACPIIndex(`<domain><devices><disk type="file" device="disk"><source file="/images/a.qcow2"/><target dev="vda"/><acpi index="0"></acpi></disk><disk type="file" device="disk"><target dev="nested"><source file="/images/nested.qcow2"><acpi index="no"></acpi></source></target></disk><disk type="file" device="disk"><source file="/images/c.qcow2"/><target dev="vdc"/><acpi index="bad"></acpi></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "vdc" || mixed[0].Source != "/images/c.qcow2" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if strings.Contains(mixed[0].Target, "bad") || strings.Contains(mixed[0].Source, "bad") {
		t.Fatal("mixed result leaked index")
	}
	if disksWithoutACPIIndex(`<domain><devices><disk type="file" device="cdrom"><source file="/images/boot.iso"/><target dev="sda"/><acpi index=""></acpi></disk></devices></domain>`) != nil {
		t.Fatal("optical disk was marked")
	}
	if disksWithoutACPIIndex(`<domain><devices><disk type="file"><source file="/images/data.qcow2"/><target dev="vda"/><acpi index=""></acpi></disk></devices></domain>`) != nil {
		t.Fatal("disk without a device kind was marked")
	}
	if disksWithoutACPIIndex(`<domain><devices><disk type="file" device="disk"><source file="/images/ok.qcow2"/><target dev="vda"/><alias name="ua-disk.0"/></disk><interface type="bridge"><acpi index=""></acpi></interface></devices></domain>`) != nil {
		t.Fatal("an interface index or a disk alias was treated as a disk ACPI index")
	}
	if disksWithoutACPIIndex(`<domain><devices><disk type="file" device="disk"><source file="/images/ok.qcow2"/><target dev="vda"/><address type="pci" index=""></address></disk></devices></domain>`) != nil {
		t.Fatal("an address index was treated as an ACPI index")
	}
	if disksWithoutACPIIndex(`<domain><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda"/><acpi index=""></acpi></disk></domain>`) != nil {
		t.Fatal("disk outside devices was marked")
	}
	if disksWithoutACPIIndex("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if disksWithoutACPIIndex("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingDiskACPIIndex(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskACPIIndexes": []missingDiskACPIIndex{{Target: "vda", Source: "/images/data.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskacpiindex", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘 ACPI 序号", "acpi index", "非负整数", "不显示序号", "不改磁盘", "data-tip", "没有写明磁盘别名", "vda", "/images/data.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "index=\"\"") || strings.Contains(body, ">bad<") {
		t.Fatal("rendered notice showed an index")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskacpiindex", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些数据盘已填写 acpi index") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "磁盘 ACPI 序号已是非负整数，没有填写 index，没有数据盘，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
