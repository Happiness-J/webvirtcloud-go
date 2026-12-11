package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMemoryDevicesWithoutACPIIndex(t *testing.T) {
	if memoryDevicesWithoutACPIIndex(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory device was marked")
	}
	if memoryDevicesWithoutACPIIndex(`<domain><devices><memory model="dimm"><target><size unit="KiB">524288</size></target></memory></devices></domain>`) != nil {
		t.Fatal("omitted address was marked")
	}
	if memoryDevicesWithoutACPIIndex(`<domain><devices><memory model="dimm"><address type="acpi"></address></memory></devices></domain>`) != nil {
		t.Fatal("omitted index was marked")
	}
	if memoryDevicesWithoutACPIIndex(`<domain><devices><memory model="dimm"><address type="dimm" index=""></address></memory></devices></domain>`) != nil {
		t.Fatal("non-acpi index was marked")
	}
	for _, value := range []string{"0", "1", "128"} {
		if memoryDevicesWithoutACPIIndex(`<domain><devices><memory model="dimm"><address type="acpi" index="`+value+`"></address></memory></devices></domain>`) != nil {
			t.Fatalf("usable acpi index %q was marked", value)
		}
	}
	blank := memoryDevicesWithoutACPIIndex(`<domain><devices><memory model="nvdimm"><address type="acpi" index=""></address></memory></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "nvdimm" {
		t.Fatalf("blank index = %+v", blank)
	}
	if memoryDevicesWithoutACPIIndex(`<domain><devices><memory model="virtio-mem"><address type=" ACPI " index=" 2 "></address></memory></devices></domain>`) != nil {
		t.Fatal("trimmed acpi index was marked")
	}
	spaces := memoryDevicesWithoutACPIIndex(`<domain><devices><memory model="virtio-mem"><address type="acpi" index="  "></address></memory></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "virtio-mem" {
		t.Fatalf("space-only index = %+v", spaces)
	}
	plus := memoryDevicesWithoutACPIIndex(`<domain><devices><memory model="dimm"><address type="acpi" index="+1"></address></memory></devices></domain>`)
	if len(plus) != 1 || plus[0].Model != "dimm" {
		t.Fatalf("signed index = %+v", plus)
	}
	negative := memoryDevicesWithoutACPIIndex(`<domain><devices><memory model="dimm"><address type="acpi" index="-1"></address></memory></devices></domain>`)
	if len(negative) != 1 || negative[0].Model != "dimm" {
		t.Fatalf("negative index = %+v", negative)
	}
	fraction := memoryDevicesWithoutACPIIndex(`<domain><devices><memory model="dimm"><address type="acpi" index="1.5"></address></memory></devices></domain>`)
	if len(fraction) != 1 {
		t.Fatalf("fraction index = %+v", fraction)
	}
	mixed := memoryDevicesWithoutACPIIndex(`<domain><devices><memory model="dimm"><address type="acpi" index="0"></address></memory><memory model="nvdimm"><address type="acpi" index=""></address></memory><memory model="virtio-pmem"><address type="dimm"></address></memory></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "nvdimm" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if memoryDevicesWithoutACPIIndex(`<domain><devices><memory model="dimm"><address type="dimm"><base>0x100</base></address></memory></devices></domain>`) != nil {
		t.Fatal("address was treated as an acpi index")
	}
	if memoryDevicesWithoutACPIIndex(`<domain><devices><memory model="dimm"><target><node><address type="acpi" index=""></address></node></target></memory></devices></domain>`) != nil {
		t.Fatal("nested index was treated as the device index")
	}
	if memoryDevicesWithoutACPIIndex(`<domain><devices><disk device="disk"><address type="acpi" index=""></address></disk></devices></domain>`) != nil {
		t.Fatal("disk was marked as a memory device")
	}
	if memoryDevicesWithoutACPIIndex(`<domain><memory unit="KiB"><address type="acpi" index=""></address></memory></domain>`) != nil {
		t.Fatal("guest memory was marked as a memory device")
	}
	if memoryDevicesWithoutACPIIndex("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if memoryDevicesWithoutACPIIndex("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingMemoryDeviceACPIIndex(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryDeviceACPIIndexes": []missingMemoryDeviceACPIIndex{{Model: "dimm"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydeviceacpiindex", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存设备 ACPI 序号", "acpi index", "不改内存", "data-tip", "没有写明内存设备地址", "dimm", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydeviceacpiindex", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些内存设备已填写 acpi index") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存设备 ACPI 序号已是非负整数，没有填写 index，没有内存设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
