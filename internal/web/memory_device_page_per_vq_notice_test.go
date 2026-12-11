package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMemoryDevicesWithoutPagePerVQ(t *testing.T) {
	if memoryDevicesWithoutPagePerVQ(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory device was marked")
	}
	if memoryDevicesWithoutPagePerVQ(`<domain><devices><memory model="dimm"><target><size unit="KiB">524288</size></target></memory></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	if memoryDevicesWithoutPagePerVQ(`<domain><devices><memory model="dimm"><driver name="vhostuser"></driver></memory></devices></domain>`) != nil {
		t.Fatal("omitted page_per_vq was marked")
	}
	for _, value := range []string{"on", "off", "ON", "Off"} {
		if memoryDevicesWithoutPagePerVQ(`<domain><devices><memory model="dimm"><driver page_per_vq="`+value+`"></driver></memory></devices></domain>`) != nil {
			t.Fatalf("usable page_per_vq %q was marked", value)
		}
	}
	blank := memoryDevicesWithoutPagePerVQ(`<domain><devices><memory model="nvdimm"><driver page_per_vq=""></driver></memory></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "nvdimm" {
		t.Fatalf("blank page_per_vq = %+v", blank)
	}
	if memoryDevicesWithoutPagePerVQ(`<domain><devices><memory model="virtio-mem"><driver page_per_vq=" off "></driver></memory></devices></domain>`) != nil {
		t.Fatal("trimmed page_per_vq was marked")
	}
	spaces := memoryDevicesWithoutPagePerVQ(`<domain><devices><memory model="virtio-mem"><driver page_per_vq="  "></driver></memory></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "virtio-mem" {
		t.Fatalf("space-only page_per_vq = %+v", spaces)
	}
	maybe := memoryDevicesWithoutPagePerVQ(`<domain><devices><memory model="dimm"><driver page_per_vq="maybe"></driver></memory></devices></domain>`)
	if len(maybe) != 1 || maybe[0].Model != "dimm" {
		t.Fatalf("unknown page_per_vq = %+v", maybe)
	}
	mixed := memoryDevicesWithoutPagePerVQ(`<domain><devices><memory model="dimm"><driver page_per_vq="on"></driver></memory><memory model="nvdimm"><driver page_per_vq=""></driver></memory><memory model="virtio-pmem"><driver></driver></memory></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "nvdimm" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if memoryDevicesWithoutPagePerVQ(`<domain><devices><memory model="dimm"><driver packed="maybe"></driver></memory></devices></domain>`) != nil {
		t.Fatal("packed was treated as page_per_vq")
	}
	if memoryDevicesWithoutPagePerVQ(`<domain><devices><memory model="dimm"><target><node><driver page_per_vq=""></driver></node></target></memory></devices></domain>`) != nil {
		t.Fatal("nested page_per_vq was treated as the device page_per_vq")
	}
	if memoryDevicesWithoutPagePerVQ(`<domain><devices><disk device="disk"><driver page_per_vq=""></driver></disk></devices></domain>`) != nil {
		t.Fatal("disk was marked as a memory device")
	}
	if memoryDevicesWithoutPagePerVQ(`<domain><memory unit="KiB"><driver page_per_vq=""></driver></memory></domain>`) != nil {
		t.Fatal("guest memory was marked as a memory device")
	}
	if memoryDevicesWithoutPagePerVQ("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if memoryDevicesWithoutPagePerVQ("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingMemoryDevicePagePerVQ(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryDevicePagePerVQs": []missingMemoryDevicePagePerVQ{{Model: "dimm"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicepagepervq", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存设备按队列分页", "driver page_per_vq", "不改内存", "data-tip", "没有写明内存设备驱动打包", "dimm", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicepagepervq", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些内存设备已填写 driver page_per_vq") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存设备按队列分页已写成 on 或 off，没有填写 page_per_vq，没有内存设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
