package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMemoryDevicesWithoutACPINodeSet(t *testing.T) {
	if memoryDevicesWithoutACPINodeSet(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory device was marked")
	}
	if memoryDevicesWithoutACPINodeSet(`<domain><devices><memory model="dimm"><address type="acpi" index="0"></address></memory></devices></domain>`) != nil {
		t.Fatal("omitted nodeset was marked")
	}
	if memoryDevicesWithoutACPINodeSet(`<domain><devices><memory model="dimm"><address type="dimm" nodeset="bad"></address></memory></devices></domain>`) != nil {
		t.Fatal("non-acpi nodeset was marked")
	}
	for _, value := range []string{"0", "12", "0-1", "0,2,5", " 1-3 ", "1-3,5,8-11", "^1", "^0-3", "0,^2,4-6", " 0 , ^1-2 , 8 "} {
		if memoryDevicesWithoutACPINodeSet(`<domain><devices><memory model="dimm"><address type="acpi" nodeset="`+value+`"></address></memory></devices></domain>`) != nil {
			t.Fatalf("usable nodeset %q was marked", value)
		}
	}
	blank := memoryDevicesWithoutACPINodeSet(`<domain><devices><memory model="nvdimm"><address type="acpi" nodeset=""></address></memory></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "nvdimm" {
		t.Fatalf("blank nodeset = %+v", blank)
	}
	padded := memoryDevicesWithoutACPINodeSet(`<domain><devices><memory model=" virtio-mem "><address type=" ACPI " nodeset="  "></address></memory></devices></domain>`)
	if len(padded) != 1 || padded[0].Model != "virtio-mem" {
		t.Fatalf("padded nodeset = %+v", padded)
	}
	for _, value := range []string{"a", "1-", "-1", "1--2", "1-2-3", "^", "0,,1", "0, ,1", "1.5", "+1", "0-^1", "^1,a"} {
		got := memoryDevicesWithoutACPINodeSet(`<domain><devices><memory model="dimm"><address type="acpi" nodeset="` + value + `"></address></memory></devices></domain>`)
		if len(got) != 1 || got[0].Model != "dimm" {
			t.Fatalf("unusable nodeset %q = %+v", value, got)
		}
	}
	unnamed := memoryDevicesWithoutACPINodeSet(`<domain><devices><memory><address type="acpi" nodeset="node"></address></memory></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := memoryDevicesWithoutACPINodeSet(`<domain><devices><memory model="dimm"><address type="acpi" index="0" nodeset="0-1,^3"></address></memory><memory model="nvdimm"><address type="acpi" nodeset="bad"></address></memory><memory model="virtio-pmem"><address type="dimm"></address></memory></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "nvdimm" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if memoryDevicesWithoutACPINodeSet(`<domain><devices><memory model="dimm"><address type="acpi" index="0"></address></memory></devices></domain>`) != nil {
		t.Fatal("acpi index was treated as a nodeset")
	}
	if memoryDevicesWithoutACPINodeSet(`<domain><devices><memory model="dimm"><target><node><address type="acpi" nodeset="bad"></address></node></target></memory></devices></domain>`) != nil {
		t.Fatal("nested nodeset was marked")
	}
	if memoryDevicesWithoutACPINodeSet(`<domain><devices><disk device="disk"><address type="acpi" nodeset="bad"></address></disk></devices></domain>`) != nil {
		t.Fatal("disk was marked as a memory device")
	}
	if memoryDevicesWithoutACPINodeSet(`<domain><numatune><memory mode="strict" nodeset="bad"/></numatune><devices><memory model="dimm"><address type="acpi" index="0"></address></memory></devices></domain>`) != nil {
		t.Fatal("guest numatune was marked as an ACPI node set")
	}
	if memoryDevicesWithoutACPINodeSet(`<domain><memory unit="KiB"><address type="acpi" nodeset="bad"></address></memory></domain>`) != nil {
		t.Fatal("guest memory was marked as a memory device")
	}
	if memoryDevicesWithoutACPINodeSet("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if memoryDevicesWithoutACPINodeSet("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingMemoryDeviceACPINodeSet(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryDeviceACPINodeSets": []missingMemoryDeviceACPINodeSet{{Model: "dimm"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydeviceacpinodeset", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存设备 ACPI 节点集", "nodeset", "不改内存", "不显示节点集", "data-tip", "没有写明内存设备 ACPI 序号", "dimm", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"0-1", "1-3,^5", "nodeset=\"bad\""} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a nodeset via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydeviceacpinodeset", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些内存设备已填写 acpi nodeset") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存设备 ACPI 节点集已填写，没有填写 nodeset，没有内存设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
