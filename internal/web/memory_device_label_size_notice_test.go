package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMemoryDevicesWithoutLabelSize(t *testing.T) {
	if memoryDevicesWithoutLabelSize(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory device was marked")
	}
	if memoryDevicesWithoutLabelSize(`<domain><devices><memory model="nvdimm"><target><size unit="KiB">524288</size></target></memory></devices></domain>`) != nil {
		t.Fatal("omitted label was marked")
	}
	if memoryDevicesWithoutLabelSize(`<domain><devices><memory model="nvdimm"></memory></devices></domain>`) != nil {
		t.Fatal("nvdimm without a target was marked")
	}
	if memoryDevicesWithoutLabelSize(`<domain><devices><memory model="nvdimm"><target><label></label></target></memory></devices></domain>`) != nil {
		t.Fatal("label without size was marked")
	}
	for _, value := range []string{"0", "128", " 2048 "} {
		if memoryDevicesWithoutLabelSize(`<domain><devices><memory model="nvdimm"><target><size unit="KiB">524288</size><label><size unit="KiB">`+value+`</size></label></target></memory></devices></domain>`) != nil {
			t.Fatalf("usable label size %q was marked", value)
		}
	}
	blank := memoryDevicesWithoutLabelSize(`<domain><devices><memory model="nvdimm"><target><label><size></size></label></target></memory></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "nvdimm" {
		t.Fatalf("blank label size = %+v", blank)
	}
	padded := memoryDevicesWithoutLabelSize(`<domain><devices><memory model=" nvdimm "><target><label><size>  </size></label></target></memory></devices></domain>`)
	if len(padded) != 1 || padded[0].Model != "nvdimm" {
		t.Fatalf("padded label size = %+v", padded)
	}
	negative := memoryDevicesWithoutLabelSize(`<domain><devices><memory model="nvdimm"><target><label><size>-1</size></label></target></memory></devices></domain>`)
	if len(negative) != 1 || negative[0].Model != "nvdimm" {
		t.Fatalf("negative label size = %+v", negative)
	}
	fractional := memoryDevicesWithoutLabelSize(`<domain><devices><memory model="nvdimm"><target><label><size>2.5</size></label></target></memory></devices></domain>`)
	if len(fractional) != 1 {
		t.Fatalf("fractional label size = %+v", fractional)
	}
	text := memoryDevicesWithoutLabelSize(`<domain><devices><memory model="nvdimm"><target><label><size>big</size></label></target></memory></devices></domain>`)
	if len(text) != 1 {
		t.Fatalf("text label size = %+v", text)
	}
	if memoryDevicesWithoutLabelSize(`<domain><devices><memory model="dimm"><target><label><size></size></label></target></memory></devices></domain>`) != nil {
		t.Fatal("dimm label size was marked")
	}
	if memoryDevicesWithoutLabelSize(`<domain><devices><memory model="virtio-pmem"><target><label><size>nope</size></label></target></memory></devices></domain>`) != nil {
		t.Fatal("virtio-pmem label size was marked")
	}
	mixed := memoryDevicesWithoutLabelSize(`<domain><devices><memory model="nvdimm"><target><label><size>128</size></label></target></memory><memory model="dimm"><target><label><size></size></label></target></memory><memory model="nvdimm"><target><label><size></size></label></target></memory></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "nvdimm" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if memoryDevicesWithoutLabelSize(`<domain><devices><memory model="nvdimm"><target><size unit="KiB"></size><label><size unit="KiB">128</size></label></target></memory></devices></domain>`) != nil {
		t.Fatal("usable label size with a blank target size was marked")
	}
	if memoryDevicesWithoutLabelSize(`<domain><devices><memory model="nvdimm"><target><label size=""></label></target></memory></devices></domain>`) != nil {
		t.Fatal("label size attribute was marked")
	}
	if memoryDevicesWithoutLabelSize(`<domain><devices><memory model="nvdimm"><target><label><size unit="KiB">128</size><node><size></size></node></label></target></memory></devices></domain>`) != nil {
		t.Fatal("nested size was treated as the label size")
	}
	if memoryDevicesWithoutLabelSize(`<domain><devices><memory model="nvdimm"><target><label><node><size></size></node></label></target></memory></devices></domain>`) != nil {
		t.Fatal("label without a direct size was marked")
	}
	if memoryDevicesWithoutLabelSize(`<domain><devices><disk device="disk"><target><label><size></size></label></target></disk></devices></domain>`) != nil {
		t.Fatal("disk was marked as a memory device")
	}
	if memoryDevicesWithoutLabelSize(`<domain><memory model="nvdimm"><target><label><size></size></label></target></memory></domain>`) != nil {
		t.Fatal("guest memory was marked as a memory device")
	}
	if memoryDevicesWithoutLabelSize("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if memoryDevicesWithoutLabelSize("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingMemoryDeviceLabelSize(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryDeviceLabelSizes": []missingMemoryDeviceLabelSize{{Model: "nvdimm"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicelabelsize", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存设备标签大小", "label", "非负整数", "nvdimm", "不改内存", "data-tip", "没有写明内存设备大小", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"524288", "2.5", "/dev/"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a label size via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicelabelsize", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 nvdimm 内存设备已填写 target label size") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存设备标签大小已写成非负整数，没有填写 label，不是 nvdimm，没有内存设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
