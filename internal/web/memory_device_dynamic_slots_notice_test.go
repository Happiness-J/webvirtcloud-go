package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMemoryDevicesWithoutDynamicSlots(t *testing.T) {
	if memoryDevicesWithoutDynamicSlots(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory device was marked")
	}
	if memoryDevicesWithoutDynamicSlots(`<domain><devices><memory model="virtio-mem"><target><size unit="KiB">524288</size></target></memory></devices></domain>`) != nil {
		t.Fatal("omitted dynamicMemslots was marked")
	}
	if memoryDevicesWithoutDynamicSlots(`<domain><devices><memory model="virtio-mem"></memory></devices></domain>`) != nil {
		t.Fatal("virtio-mem without a target was marked")
	}
	for _, value := range []string{"yes", "no", " YES ", " No "} {
		if memoryDevicesWithoutDynamicSlots(`<domain><devices><memory model="virtio-mem"><target dynamicMemslots="`+value+`"><size unit="KiB">524288</size></target></memory></devices></domain>`) != nil {
			t.Fatalf("usable dynamicMemslots %q was marked", value)
		}
	}
	blank := memoryDevicesWithoutDynamicSlots(`<domain><devices><memory model="virtio-mem"><target dynamicMemslots=""></target></memory></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio-mem" {
		t.Fatalf("blank dynamicMemslots = %+v", blank)
	}
	padded := memoryDevicesWithoutDynamicSlots(`<domain><devices><memory model=" virtio-mem "><target dynamicMemslots="  "></target></memory></devices></domain>`)
	if len(padded) != 1 || padded[0].Model != "virtio-mem" {
		t.Fatalf("padded dynamicMemslots = %+v", padded)
	}
	unknown := memoryDevicesWithoutDynamicSlots(`<domain><devices><memory model="virtio-mem"><target dynamicMemslots="on"></target></memory></devices></domain>`)
	if len(unknown) != 1 || unknown[0].Model != "virtio-mem" {
		t.Fatalf("unknown dynamicMemslots = %+v", unknown)
	}
	if memoryDevicesWithoutDynamicSlots(`<domain><devices><memory model="dimm"><target dynamicMemslots=""></target></memory></devices></domain>`) != nil {
		t.Fatal("dimm dynamicMemslots was marked")
	}
	if memoryDevicesWithoutDynamicSlots(`<domain><devices><memory model="virtio-pmem"><target dynamicMemslots="maybe"></target></memory></devices></domain>`) != nil {
		t.Fatal("virtio-pmem dynamicMemslots was marked")
	}
	mixed := memoryDevicesWithoutDynamicSlots(`<domain><devices><memory model="virtio-mem"><target dynamicMemslots="yes"></target></memory><memory model="dimm"><target dynamicMemslots=""></target></memory><memory model="virtio-mem"><target dynamicMemslots="on"></target></memory></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "virtio-mem" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if memoryDevicesWithoutDynamicSlots(`<domain><devices><memory model="virtio-mem" dynamicMemslots="on"><target><size unit="KiB">4</size></target></memory></devices></domain>`) != nil {
		t.Fatal("device-level dynamicMemslots was marked")
	}
	if memoryDevicesWithoutDynamicSlots(`<domain><devices><disk device="disk"><driver discard="unmap"/></disk></devices></domain>`) != nil {
		t.Fatal("disk was marked as a memory device")
	}
	if memoryDevicesWithoutDynamicSlots(`<domain><memory model="virtio-mem"><target dynamicMemslots=""></target></memory></domain>`) != nil {
		t.Fatal("guest memory was marked as a memory device")
	}
	if memoryDevicesWithoutDynamicSlots("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if memoryDevicesWithoutDynamicSlots("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingMemoryDeviceDynamicSlots(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryDeviceDynamicSlots": []missingMemoryDeviceDynamicSlots{{Model: "virtio-mem"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicedynamicslots", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存设备动态槽", "dynamicMemslots", "yes", "no", "virtio-mem", "不改内存", "data-tip", "没有写明内存设备型号", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"524288", "/dev/"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a dynamic slot value via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicedynamicslots", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 virtio-mem 内存设备已填写 target dynamicMemslots") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存设备动态槽已写成 yes 或 no") {
		t.Fatal("clear state was not rendered")
	}
}
