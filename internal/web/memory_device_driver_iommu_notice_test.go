package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMemoryDevicesWithoutDriverIOMMU(t *testing.T) {
	if memoryDevicesWithoutDriverIOMMU(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory device was marked")
	}
	if memoryDevicesWithoutDriverIOMMU(`<domain><devices><memory model="dimm"><target><size unit="KiB">524288</size></target></memory></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	if memoryDevicesWithoutDriverIOMMU(`<domain><devices><memory model="dimm"><driver name="vhostuser"></driver></memory></devices></domain>`) != nil {
		t.Fatal("omitted iommu was marked")
	}
	for _, value := range []string{"on", "off", "ON", "Off"} {
		if memoryDevicesWithoutDriverIOMMU(`<domain><devices><memory model="dimm"><driver iommu="`+value+`"></driver></memory></devices></domain>`) != nil {
			t.Fatalf("usable iommu %q was marked", value)
		}
	}
	blank := memoryDevicesWithoutDriverIOMMU(`<domain><devices><memory model="nvdimm"><driver iommu=""></driver></memory></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "nvdimm" {
		t.Fatalf("blank iommu = %+v", blank)
	}
	if memoryDevicesWithoutDriverIOMMU(`<domain><devices><memory model="virtio-mem"><driver iommu=" off "></driver></memory></devices></domain>`) != nil {
		t.Fatal("trimmed iommu was marked")
	}
	spaces := memoryDevicesWithoutDriverIOMMU(`<domain><devices><memory model="virtio-mem"><driver iommu="  "></driver></memory></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "virtio-mem" {
		t.Fatalf("space-only iommu = %+v", spaces)
	}
	maybe := memoryDevicesWithoutDriverIOMMU(`<domain><devices><memory model="dimm"><driver iommu="maybe"></driver></memory></devices></domain>`)
	if len(maybe) != 1 || maybe[0].Model != "dimm" {
		t.Fatalf("unknown iommu = %+v", maybe)
	}
	mixed := memoryDevicesWithoutDriverIOMMU(`<domain><devices><memory model="dimm"><driver iommu="on"></driver></memory><memory model="nvdimm"><driver iommu=""></driver></memory><memory model="virtio-pmem"><driver></driver></memory></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "nvdimm" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if memoryDevicesWithoutDriverIOMMU(`<domain><devices><memory model="dimm"><driver packed="maybe"></driver></memory></devices></domain>`) != nil {
		t.Fatal("packed was treated as iommu")
	}
	if memoryDevicesWithoutDriverIOMMU(`<domain><devices><memory model="dimm"><target><node><driver iommu=""></driver></node></target></memory></devices></domain>`) != nil {
		t.Fatal("nested iommu was treated as the device iommu")
	}
	if memoryDevicesWithoutDriverIOMMU(`<domain><devices><disk device="disk"><driver iommu=""></driver></disk></devices></domain>`) != nil {
		t.Fatal("disk was marked as a memory device")
	}
	if memoryDevicesWithoutDriverIOMMU(`<domain><memory unit="KiB"><driver iommu=""></driver></memory></domain>`) != nil {
		t.Fatal("guest memory was marked as a memory device")
	}
	if memoryDevicesWithoutDriverIOMMU("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if memoryDevicesWithoutDriverIOMMU("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingMemoryDeviceDriverIOMMU(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryDeviceDriverIOMMUs": []missingMemoryDeviceDriverIOMMU{{Model: "dimm"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicedriveriommu", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存设备驱动 IOMMU", "driver iommu", "不改内存", "data-tip", "没有写明内存设备驱动打包", "dimm", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicedriveriommu", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些内存设备已填写 driver iommu") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存设备驱动 IOMMU 已写成 on 或 off，没有填写 iommu，没有内存设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
