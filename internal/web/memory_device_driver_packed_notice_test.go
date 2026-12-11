package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMemoryDevicesWithoutDriverPacked(t *testing.T) {
	if memoryDevicesWithoutDriverPacked(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory device was marked")
	}
	if memoryDevicesWithoutDriverPacked(`<domain><devices><memory model="dimm"><target><size unit="KiB">524288</size></target></memory></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	if memoryDevicesWithoutDriverPacked(`<domain><devices><memory model="dimm"><driver name="vhostuser"></driver></memory></devices></domain>`) != nil {
		t.Fatal("omitted packed was marked")
	}
	for _, value := range []string{"on", "off", "ON", "Off"} {
		if memoryDevicesWithoutDriverPacked(`<domain><devices><memory model="dimm"><driver packed="`+value+`"></driver></memory></devices></domain>`) != nil {
			t.Fatalf("usable packed %q was marked", value)
		}
	}
	blank := memoryDevicesWithoutDriverPacked(`<domain><devices><memory model="nvdimm"><driver packed=""></driver></memory></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "nvdimm" {
		t.Fatalf("blank packed = %+v", blank)
	}
	if memoryDevicesWithoutDriverPacked(`<domain><devices><memory model="virtio-mem"><driver packed=" off "></driver></memory></devices></domain>`) != nil {
		t.Fatal("trimmed packed was marked")
	}
	spaces := memoryDevicesWithoutDriverPacked(`<domain><devices><memory model="virtio-mem"><driver packed="  "></driver></memory></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "virtio-mem" {
		t.Fatalf("space-only packed = %+v", spaces)
	}
	maybe := memoryDevicesWithoutDriverPacked(`<domain><devices><memory model="dimm"><driver packed="maybe"></driver></memory></devices></domain>`)
	if len(maybe) != 1 || maybe[0].Model != "dimm" {
		t.Fatalf("unknown packed = %+v", maybe)
	}
	mixed := memoryDevicesWithoutDriverPacked(`<domain><devices><memory model="dimm"><driver packed="on"></driver></memory><memory model="nvdimm"><driver packed=""></driver></memory><memory model="virtio-pmem"><driver></driver></memory></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "nvdimm" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if memoryDevicesWithoutDriverPacked(`<domain><devices><memory model="dimm"><target><size unit="KiB">524288</size></target><driver name="vhostuser"></driver></memory></devices></domain>`) != nil {
		t.Fatal("model was treated as packed")
	}
	if memoryDevicesWithoutDriverPacked(`<domain><devices><memory model="dimm"><target><node><driver packed=""></driver></node></target></memory></devices></domain>`) != nil {
		t.Fatal("nested packed was treated as the device packed")
	}
	if memoryDevicesWithoutDriverPacked(`<domain><devices><disk device="disk"><driver packed=""></driver></disk></devices></domain>`) != nil {
		t.Fatal("disk was marked as a memory device")
	}
	if memoryDevicesWithoutDriverPacked(`<domain><memory unit="KiB"><driver packed=""></driver></memory></domain>`) != nil {
		t.Fatal("guest memory was marked as a memory device")
	}
	if memoryDevicesWithoutDriverPacked("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if memoryDevicesWithoutDriverPacked("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingMemoryDeviceDriverPacked(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryDeviceDriverPackeds": []missingMemoryDeviceDriverPacked{{Model: "dimm"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicedriverpacked", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存设备驱动打包", "driver packed", "不改内存", "data-tip", "没有写明内存设备型号", "dimm", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicedriverpacked", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些内存设备已填写 driver packed") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存设备驱动打包已写成 on 或 off，没有填写 packed，没有内存设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
