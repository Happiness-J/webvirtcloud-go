package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMemoryDevicesWithoutReadOnly(t *testing.T) {
	if memoryDevicesWithoutReadOnly(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory device was marked")
	}
	if memoryDevicesWithoutReadOnly(`<domain><devices><memory model="nvdimm"><target><size unit="KiB">524288</size></target></memory></devices></domain>`) != nil {
		t.Fatal("omitted readonly was marked")
	}
	for _, value := range []string{`<readonly/>`, `<readonly></readonly>`} {
		if memoryDevicesWithoutReadOnly(`<domain><devices><memory model="nvdimm"><target><size unit="KiB">4</size>`+value+`</target></memory></devices></domain>`) != nil {
			t.Fatalf("empty readonly %q was marked", value)
		}
	}
	text := memoryDevicesWithoutReadOnly(`<domain><devices><memory model="nvdimm"><target><readonly>yes</readonly></target></memory></devices></domain>`)
	if len(text) != 1 || text[0].Model != "nvdimm" {
		t.Fatalf("text readonly = %+v", text)
	}
	child := memoryDevicesWithoutReadOnly(`<domain><devices><memory model=" NVDIMM "><target><readonly><size>1</size></readonly></target></memory></devices></domain>`)
	if len(child) != 1 || child[0].Model != "NVDIMM" {
		t.Fatalf("child readonly = %+v", child)
	}
	spaces := memoryDevicesWithoutReadOnly(`<domain><devices><memory model="nvdimm"><target><readonly>  </readonly></target></memory></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "nvdimm" {
		t.Fatalf("space-only readonly = %+v", spaces)
	}
	unnamed := memoryDevicesWithoutReadOnly(`<domain><devices><memory model="nvdimm"><target><readonly>yes</readonly></target></memory></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "nvdimm" {
		t.Fatalf("named = %+v", unnamed)
	}
	mixed := memoryDevicesWithoutReadOnly(`<domain><devices><memory model="nvdimm"><target><readonly/></target></memory><memory model="nvdimm"><target><readonly>yes</readonly></target></memory><memory model="dimm"><target><readonly>yes</readonly></target></memory></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "nvdimm" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if memoryDevicesWithoutReadOnly(`<domain><devices><memory model="dimm"><target><readonly>yes</readonly></target></memory></devices></domain>`) != nil {
		t.Fatal("other model was marked")
	}
	if memoryDevicesWithoutReadOnly(`<domain><devices><memory model="virtio-pmem"><target><readonly>yes</readonly></target></memory></devices></domain>`) != nil {
		t.Fatal("virtio-pmem was marked")
	}
	if memoryDevicesWithoutReadOnly(`<domain><devices><memory model="nvdimm"><target><label><size unit="KiB">128</size></label></target></memory></devices></domain>`) != nil {
		t.Fatal("label size was treated as readonly")
	}
	if memoryDevicesWithoutReadOnly(`<domain><devices><memory model="nvdimm" readonly="yes"><target><size unit="KiB">4</size></target></memory></devices></domain>`) != nil {
		t.Fatal("readonly attribute was marked")
	}
	if memoryDevicesWithoutReadOnly(`<domain><devices><memory model="nvdimm"><readonly>yes</readonly><target><size unit="KiB">4</size></target></memory></devices></domain>`) != nil {
		t.Fatal("readonly outside target was marked")
	}
	if memoryDevicesWithoutReadOnly(`<domain><devices><memory model="nvdimm"><target><label><readonly>yes</readonly></label></target></memory></devices></domain>`) != nil {
		t.Fatal("nested readonly was marked")
	}
	if memoryDevicesWithoutReadOnly(`<domain><devices><disk device="disk"><readonly/></disk></devices></domain>`) != nil {
		t.Fatal("disk was marked as a memory device")
	}
	if memoryDevicesWithoutReadOnly(`<domain><memory model="nvdimm"><target><readonly>yes</readonly></target></memory></domain>`) != nil {
		t.Fatal("guest memory was marked as a memory device")
	}
	if memoryDevicesWithoutReadOnly("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if memoryDevicesWithoutReadOnly("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingMemoryDeviceReadOnly(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryDeviceReadOnly": []missingMemoryDeviceReadOnly{{Model: "nvdimm"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicereadonly", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存设备只读", "readonly", "不改内存", "data-tip", "没有写明内存设备标签大小", "nvdimm", "未写型号", "空元素"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"<readonly>yes</readonly>", "secret-label"} {
		if strings.Contains(body, secret) {
			t.Fatalf("notice leaked %s", secret)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicereadonly", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 nvdimm 内存设备已填写 target readonly") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存设备只读已写成空元素，没有填写 readonly，不是 nvdimm，没有内存设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
