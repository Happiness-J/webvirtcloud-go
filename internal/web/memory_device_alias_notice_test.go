package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMemoryDevicesWithoutAlias(t *testing.T) {
	if memoryDevicesWithoutAlias(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory device was marked")
	}
	if memoryDevicesWithoutAlias(`<domain><devices><memory model="dimm"><target><size unit="KiB">524288</size></target></memory></devices></domain>`) != nil {
		t.Fatal("omitted alias was marked")
	}
	for _, value := range []string{"dimm0", "ua-mem", "mem.0", "mem_1"} {
		if memoryDevicesWithoutAlias(`<domain><devices><memory model="dimm"><alias name="`+value+`"></alias></memory></devices></domain>`) != nil {
			t.Fatalf("usable alias %q was marked", value)
		}
	}
	blank := memoryDevicesWithoutAlias(`<domain><devices><memory model="nvdimm"><alias name=""></alias></memory></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "nvdimm" {
		t.Fatalf("blank alias = %+v", blank)
	}
	missingName := memoryDevicesWithoutAlias(`<domain><devices><memory model="virtio-mem"><alias></alias></memory></devices></domain>`)
	if len(missingName) != 1 || missingName[0].Model != "virtio-mem" {
		t.Fatalf("missing alias name = %+v", missingName)
	}
	padded := memoryDevicesWithoutAlias(`<domain><devices><memory model=" dimm "><alias name=" mem0 "></alias></memory></devices></domain>`)
	if len(padded) != 1 || padded[0].Model != "dimm" {
		t.Fatalf("padded alias = %+v", padded)
	}
	spaced := memoryDevicesWithoutAlias(`<domain><devices><memory model="dimm"><alias name="mem 0"></alias></memory></devices></domain>`)
	if len(spaced) != 1 || spaced[0].Model != "dimm" {
		t.Fatalf("spaced alias = %+v", spaced)
	}
	slash := memoryDevicesWithoutAlias(`<domain><devices><memory model="dimm"><alias name="mem/0"></alias></memory></devices></domain>`)
	if len(slash) != 1 {
		t.Fatalf("slash alias = %+v", slash)
	}
	mixed := memoryDevicesWithoutAlias(`<domain><devices><memory model="dimm"><alias name="dimm0"></alias></memory><memory model="nvdimm"><alias name=""></alias></memory><memory model="virtio-pmem"></memory></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "nvdimm" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if memoryDevicesWithoutAlias(`<domain><devices><memory model="dimm"><uuid>11111111-1111-1111-1111-111111111111</uuid></memory></devices></domain>`) != nil {
		t.Fatal("identifier was treated as an alias")
	}
	if memoryDevicesWithoutAlias(`<domain><devices><memory model="dimm"><target><node><alias name=""></alias></node></target></memory></devices></domain>`) != nil {
		t.Fatal("nested alias was treated as the device alias")
	}
	if memoryDevicesWithoutAlias(`<domain><devices><disk device="disk"><alias name=""></alias></disk></devices></domain>`) != nil {
		t.Fatal("disk was marked as a memory device")
	}
	if memoryDevicesWithoutAlias(`<domain><memory model="dimm"><alias name=""></alias></memory></domain>`) != nil {
		t.Fatal("guest memory was marked as a memory device")
	}
	if memoryDevicesWithoutAlias("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if memoryDevicesWithoutAlias("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingMemoryDeviceAlias(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryDeviceAliases": []missingMemoryDeviceAlias{{Model: "dimm"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicealias", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存设备别名", "alias", "不改内存", "data-tip", "没有写明内存设备标识", "dimm", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"ua-secret", "/dev/"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered an alias via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicealias", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些内存设备已填写 alias") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存设备别名已由字母、数字、下划线、连字符或点组成，没有填写 alias，没有内存设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
