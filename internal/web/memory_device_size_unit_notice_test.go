package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMemoryDevicesWithoutSizeUnit(t *testing.T) {
	if memoryDevicesWithoutSizeUnit(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a memory device was marked")
	}
	if memoryDevicesWithoutSizeUnit(`<domain><devices><memory model="dimm"><target><node>0</node></target></memory></devices></domain>`) {
		t.Fatal("omitted size was marked")
	}
	if !memoryDevicesWithoutSizeUnit(`<domain><devices><memory model="dimm"><target><size>524288</size></target></memory></devices></domain>`) {
		t.Fatal("size without a unit was not marked")
	}
	if !memoryDevicesWithoutSizeUnit(`<domain><devices><memory model="dimm"><target><size unit="">524288</size></target></memory></devices></domain>`) {
		t.Fatal("blank unit was not marked")
	}
	if !memoryDevicesWithoutSizeUnit(`<domain><devices><memory model="dimm"><target><size unit="  ">524288</size></target></memory></devices></domain>`) {
		t.Fatal("padded blank unit was not marked")
	}
	if !memoryDevicesWithoutSizeUnit(`<domain><devices><memory model="dimm"><target><size unit="pages">4</size></target></memory></devices></domain>`) {
		t.Fatal("unknown unit was not marked")
	}
	for _, value := range []string{"b", "bytes", "KB", "K", "KiB", "MB", "M", "MiB", "GB", "G", "GiB", "TB", "T", "TiB", " mib "} {
		if memoryDevicesWithoutSizeUnit(`<domain><devices><memory model="dimm"><target><size unit="` + value + `">4</size></target></memory></devices></domain>`) {
			t.Fatalf("known unit %q was marked", value)
		}
	}
	if !memoryDevicesWithoutSizeUnit(`<domain><devices><memory model="dimm"><target><size unit="KiB">524288</size></target></memory><memory model="nvdimm"><target><size unit="pages">1</size></target></memory></devices></domain>`) {
		t.Fatal("a second device with an invalid unit was not marked")
	}
	if memoryDevicesWithoutSizeUnit(`<domain><memory unit="pages">1048576</memory></domain>`) {
		t.Fatal("guest memory size was marked as a device")
	}
	if memoryDevicesWithoutSizeUnit(`<domain><devices><shmem name="ivshmem"><size unit="pages">16</size></shmem></devices></domain>`) {
		t.Fatal("shared memory was marked as a memory device")
	}
	if memoryDevicesWithoutSizeUnit("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if memoryDevicesWithoutSizeUnit("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingMemoryDeviceSizeUnit(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryDeviceSizeUnit": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicesizeunit", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存设备大小单位", "unit", "KiB", "TiB", "不改内存", "data-tip", "没有写明内存设备大小"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicesizeunit", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "大小单位已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
