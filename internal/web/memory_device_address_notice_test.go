package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMemoryDevicesWithoutAddress(t *testing.T) {
	if memoryDevicesWithoutAddress(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory device was marked")
	}
	missing := memoryDevicesWithoutAddress(`<domain><devices><memory model="dimm"><target><size unit="KiB">524288</size><node>0</node></target></memory></devices></domain>`)
	if len(missing) != 1 || missing[0].Model != "dimm" {
		t.Fatal("memory device without an address type was not marked")
	}
	blank := memoryDevicesWithoutAddress(`<domain><devices><memory model="nvdimm"><address type="  "></address></memory></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "nvdimm" {
		t.Fatal("blank address type was not marked")
	}
	unnamed := memoryDevicesWithoutAddress(`<domain><devices><memory></memory></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatal("memory device without a model or address was not marked")
	}
	if memoryDevicesWithoutAddress(`<domain><devices><memory model="virtio-mem"><target><size unit="KiB">524288</size></target><address type="dimm"></address></memory></devices></domain>`) != nil {
		t.Fatal("memory device with an address type was marked")
	}
	mixed := memoryDevicesWithoutAddress(`<domain><devices><memory model="dimm"><address type="dimm"></address></memory><memory model="virtio-pmem"></memory></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "virtio-pmem" {
		t.Fatal("one unset address among addressed devices was not marked")
	}
	if memoryDevicesWithoutAddress(`<domain><devices><memballoon model="virtio"></memballoon></devices></domain>`) != nil {
		t.Fatal("memory balloon was marked as a memory device")
	}
	if memoryDevicesWithoutAddress(`<domain><memory unit="KiB">1048576</memory></domain>`) != nil {
		t.Fatal("guest memory was marked as a memory device")
	}
	if memoryDevicesWithoutAddress("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if memoryDevicesWithoutAddress("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingMemoryDeviceAddress(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryDeviceAddresses": []missingMemoryDeviceAddress{{Model: "dimm"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydeviceaddress", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存设备地址", "address type", "不改内存", "data-tip", "没有写明内存设备型号", "dimm", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydeviceaddress", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些内存设备没有填写 address type") {
		t.Fatal("empty data rendered the missing notice")
	}
}
