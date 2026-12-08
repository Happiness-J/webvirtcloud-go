package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMemoryDevicesWithoutSize(t *testing.T) {
	if memoryDevicesWithoutSize(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory device was marked")
	}
	missing := memoryDevicesWithoutSize(`<domain><devices><memory model="dimm"><target><node>0</node></target></memory></devices></domain>`)
	if len(missing) != 1 || missing[0].Model != "dimm" {
		t.Fatal("memory device without a target size was not marked")
	}
	blank := memoryDevicesWithoutSize(`<domain><devices><memory model="nvdimm"><target><size unit="KiB">  </size></target></memory></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "nvdimm" {
		t.Fatal("blank target size was not marked")
	}
	unnamed := memoryDevicesWithoutSize(`<domain><devices><memory></memory></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatal("memory device without a model or size was not marked")
	}
	if memoryDevicesWithoutSize(`<domain><devices><memory model="virtio-mem"><target><size unit="KiB">524288</size></target></memory></devices></domain>`) != nil {
		t.Fatal("memory device with a target size was marked")
	}
	mixed := memoryDevicesWithoutSize(`<domain><devices><memory model="dimm"><target><size unit="KiB">524288</size><node>0</node></target></memory><memory model="virtio-pmem"><target><node>1</node></target></memory></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "virtio-pmem" {
		t.Fatal("one unset size among sized devices was not marked")
	}
	if memoryDevicesWithoutSize(`<domain><memory unit="KiB">1048576</memory></domain>`) != nil {
		t.Fatal("guest memory size was marked as a device")
	}
	if memoryDevicesWithoutSize(`<domain><devices><shmem name="ivshmem"><size unit="M">16</size></shmem></devices></domain>`) != nil {
		t.Fatal("shared memory was marked as a memory device")
	}
	if memoryDevicesWithoutSize("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if memoryDevicesWithoutSize("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingMemoryDeviceSize(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryDeviceSizes": []missingMemoryDeviceSize{{Model: "dimm"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicesize", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存设备大小", "target size", "不改内存", "data-tip", "没有写明内存设备型号", "dimm", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicesize", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些内存设备没有填写 target size") {
		t.Fatal("empty data rendered the missing notice")
	}
}
