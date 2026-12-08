package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMemoryDevicesWithoutModel(t *testing.T) {
	if memoryDevicesWithoutModel(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a memory device was marked")
	}
	if !memoryDevicesWithoutModel(`<domain><devices><memory><target><size unit="KiB">524288</size><node>0</node></target></memory></devices></domain>`) {
		t.Fatal("memory device without a model was not marked")
	}
	if !memoryDevicesWithoutModel(`<domain><devices><memory model="  "></memory></devices></domain>`) {
		t.Fatal("blank model was not marked")
	}
	if !memoryDevicesWithoutModel(`<domain><devices><memory model="other"></memory></devices></domain>`) {
		t.Fatal("unknown model was not marked")
	}
	for _, model := range []string{"dimm", "nvdimm", "virtio-pmem", "virtio-mem", "sgx-epc"} {
		if memoryDevicesWithoutModel(`<domain><devices><memory model="` + model + `"><target><size unit="KiB">524288</size></target></memory></devices></domain>`) {
			t.Fatalf("%s was marked", model)
		}
	}
	if !memoryDevicesWithoutModel(`<domain><devices><memory model="dimm"></memory><memory></memory></devices></domain>`) {
		t.Fatal("one unset model among known models was not marked")
	}
	if memoryDevicesWithoutModel(`<domain><memoryBacking><source type="memfd"/></memoryBacking></domain>`) {
		t.Fatal("memory source without a memory device was marked")
	}
	if memoryDevicesWithoutModel(`<domain><devices><memballoon model="virtio"/></devices></domain>`) {
		t.Fatal("memory balloon without a memory device was marked")
	}
	if memoryDevicesWithoutModel("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if memoryDevicesWithoutModel("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingMemoryDeviceModel(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryDeviceModel": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicemodel", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存设备型号", "model", "virtio-mem", "sgx-epc", "不改内存", "data-tip", "没有写明内存来源"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicemodel", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有内存设备") {
		t.Fatal("empty data rendered the missing notice")
	}
}
