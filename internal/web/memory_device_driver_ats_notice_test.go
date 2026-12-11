package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMemoryDevicesWithoutDriverATS(t *testing.T) {
	if memoryDevicesWithoutDriverATS(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory device was marked")
	}
	if memoryDevicesWithoutDriverATS(`<domain><devices><memory model="dimm"><target><size unit="KiB">524288</size></target></memory></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	if memoryDevicesWithoutDriverATS(`<domain><devices><memory model="dimm"><driver name="vhostuser"></driver></memory></devices></domain>`) != nil {
		t.Fatal("omitted ats was marked")
	}
	for _, value := range []string{"on", "off", "ON", "Off"} {
		if memoryDevicesWithoutDriverATS(`<domain><devices><memory model="dimm"><driver ats="`+value+`"></driver></memory></devices></domain>`) != nil {
			t.Fatalf("usable ats %q was marked", value)
		}
	}
	blank := memoryDevicesWithoutDriverATS(`<domain><devices><memory model="nvdimm"><driver ats=""></driver></memory></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "nvdimm" {
		t.Fatalf("blank ats = %+v", blank)
	}
	if memoryDevicesWithoutDriverATS(`<domain><devices><memory model="virtio-mem"><driver ats=" off "></driver></memory></devices></domain>`) != nil {
		t.Fatal("trimmed ats was marked")
	}
	spaces := memoryDevicesWithoutDriverATS(`<domain><devices><memory model="virtio-mem"><driver ats="  "></driver></memory></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "virtio-mem" {
		t.Fatalf("space-only ats = %+v", spaces)
	}
	maybe := memoryDevicesWithoutDriverATS(`<domain><devices><memory model="dimm"><driver ats="maybe"></driver></memory></devices></domain>`)
	if len(maybe) != 1 || maybe[0].Model != "dimm" {
		t.Fatalf("unknown ats = %+v", maybe)
	}
	mixed := memoryDevicesWithoutDriverATS(`<domain><devices><memory model="dimm"><driver ats="on"></driver></memory><memory model="nvdimm"><driver ats=""></driver></memory><memory model="virtio-pmem"><driver></driver></memory></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "nvdimm" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if memoryDevicesWithoutDriverATS(`<domain><devices><memory model="dimm"><driver iommu="maybe"></driver></memory></devices></domain>`) != nil {
		t.Fatal("iommu was treated as ats")
	}
	if memoryDevicesWithoutDriverATS(`<domain><devices><memory model="dimm"><target><node><driver ats=""></driver></node></target></memory></devices></domain>`) != nil {
		t.Fatal("nested ats was treated as the device ats")
	}
	if memoryDevicesWithoutDriverATS(`<domain><devices><disk device="disk"><driver ats=""></driver></disk></devices></domain>`) != nil {
		t.Fatal("disk was marked as a memory device")
	}
	if memoryDevicesWithoutDriverATS(`<domain><memory unit="KiB"><driver ats=""></driver></memory></domain>`) != nil {
		t.Fatal("guest memory was marked as a memory device")
	}
	if memoryDevicesWithoutDriverATS("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if memoryDevicesWithoutDriverATS("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingMemoryDeviceDriverATS(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryDeviceDriverATSs": []missingMemoryDeviceDriverATS{{Model: "dimm"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicedriverats", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存设备地址类型服务", "driver ats", "不改内存", "data-tip", "没有写明内存设备驱动打包", "dimm", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicedriverats", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些内存设备已填写 driver ats") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存设备地址类型服务已写成 on 或 off，没有填写 ats，没有内存设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
