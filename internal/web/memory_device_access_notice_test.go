package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMemoryDevicesWithoutAccess(t *testing.T) {
	if memoryDevicesWithoutAccess(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory device was marked")
	}
	if memoryDevicesWithoutAccess(`<domain><devices><memory model="dimm"><target><size unit="KiB">524288</size></target></memory></devices></domain>`) != nil {
		t.Fatal("omitted access was marked")
	}
	for _, value := range []string{"shared", "private", " SHARED ", " Private "} {
		if memoryDevicesWithoutAccess(`<domain><devices><memory model="dimm" access="`+value+`"><target><size unit="KiB">4</size></target></memory></devices></domain>`) != nil {
			t.Fatalf("usable access %q was marked", value)
		}
	}
	blank := memoryDevicesWithoutAccess(`<domain><devices><memory model="nvdimm" access=""></memory></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "nvdimm" {
		t.Fatalf("blank access = %+v", blank)
	}
	padded := memoryDevicesWithoutAccess(`<domain><devices><memory model="virtio-mem" access="  "></memory></devices></domain>`)
	if len(padded) != 1 || padded[0].Model != "virtio-mem" {
		t.Fatalf("padded access = %+v", padded)
	}
	unknown := memoryDevicesWithoutAccess(`<domain><devices><memory model="dimm" access="default"></memory></devices></domain>`)
	if len(unknown) != 1 || unknown[0].Model != "dimm" {
		t.Fatalf("unknown access = %+v", unknown)
	}
	unnamed := memoryDevicesWithoutAccess(`<domain><devices><memory access="maybe"></memory></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := memoryDevicesWithoutAccess(`<domain><devices><memory model="dimm" access="shared"></memory><memory model="virtio-pmem" access="public"></memory></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "virtio-pmem" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if memoryDevicesWithoutAccess(`<domain><memoryBacking><access mode="shared"/></memoryBacking><devices><memory model="dimm"><target><size unit="KiB">4</size></target></memory></devices></domain>`) != nil {
		t.Fatal("guest-wide access was marked as a memory device")
	}
	if memoryDevicesWithoutAccess(`<domain><devices><disk device="disk"><shareable/></disk></devices></domain>`) != nil {
		t.Fatal("disk was marked as a memory device")
	}
	if memoryDevicesWithoutAccess(`<domain><memory access="shared">1048576</memory></domain>`) != nil {
		t.Fatal("guest memory was marked as a memory device")
	}
	if memoryDevicesWithoutAccess("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if memoryDevicesWithoutAccess("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingMemoryDeviceAccess(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryDeviceAccesses": []missingMemoryDeviceAccess{{Model: "dimm"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydeviceaccess", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存设备访问模式", "access", "shared", "private", "不改内存", "data-tip", "没有写明内存访问方式", "dimm", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydeviceaccess", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些内存设备已填写 access") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存设备访问模式已写成 shared 或 private") {
		t.Fatal("clear state was not rendered")
	}
}
