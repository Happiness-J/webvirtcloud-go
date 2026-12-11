package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMemoryDevicesWithoutRequested(t *testing.T) {
	if memoryDevicesWithoutRequested(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory device was marked")
	}
	if memoryDevicesWithoutRequested(`<domain><devices><memory model="virtio-mem"><target><size unit="KiB">524288</size></target></memory></devices></domain>`) != nil {
		t.Fatal("omitted requested was marked")
	}
	if memoryDevicesWithoutRequested(`<domain><devices><memory model="virtio-mem"></memory></devices></domain>`) != nil {
		t.Fatal("virtio-mem without a target was marked")
	}
	for _, value := range []string{"0", "524288", " 1048576 "} {
		if memoryDevicesWithoutRequested(`<domain><devices><memory model="virtio-mem"><target><size unit="KiB">524288</size><requested>`+value+`</requested></target></memory></devices></domain>`) != nil {
			t.Fatalf("usable requested %q was marked", value)
		}
	}
	blank := memoryDevicesWithoutRequested(`<domain><devices><memory model="virtio-mem"><target><requested></requested></target></memory></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio-mem" {
		t.Fatalf("blank requested = %+v", blank)
	}
	padded := memoryDevicesWithoutRequested(`<domain><devices><memory model=" virtio-mem "><target><requested>  </requested></target></memory></devices></domain>`)
	if len(padded) != 1 || padded[0].Model != "virtio-mem" {
		t.Fatalf("padded requested = %+v", padded)
	}
	negative := memoryDevicesWithoutRequested(`<domain><devices><memory model="virtio-mem"><target><requested>-1</requested></target></memory></devices></domain>`)
	if len(negative) != 1 || negative[0].Model != "virtio-mem" {
		t.Fatalf("negative requested = %+v", negative)
	}
	fractional := memoryDevicesWithoutRequested(`<domain><devices><memory model="virtio-mem"><target><requested>2.5</requested></target></memory></devices></domain>`)
	if len(fractional) != 1 {
		t.Fatalf("fractional requested = %+v", fractional)
	}
	text := memoryDevicesWithoutRequested(`<domain><devices><memory model="virtio-mem"><target><requested>big</requested></target></memory></devices></domain>`)
	if len(text) != 1 {
		t.Fatalf("text requested = %+v", text)
	}
	if memoryDevicesWithoutRequested(`<domain><devices><memory model="dimm"><target><requested></requested></target></memory></devices></domain>`) != nil {
		t.Fatal("dimm requested was marked")
	}
	if memoryDevicesWithoutRequested(`<domain><devices><memory model="virtio-pmem"><target><requested>nope</requested></target></memory></devices></domain>`) != nil {
		t.Fatal("virtio-pmem requested was marked")
	}
	mixed := memoryDevicesWithoutRequested(`<domain><devices><memory model="virtio-mem"><target><requested>524288</requested></target></memory><memory model="dimm"><target><requested></requested></target></memory><memory model="virtio-mem"><target><requested></requested></target></memory></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "virtio-mem" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if memoryDevicesWithoutRequested(`<domain><devices><disk device="disk"><driver discard="unmap"/></disk></devices></domain>`) != nil {
		t.Fatal("disk was marked as a memory device")
	}
	if memoryDevicesWithoutRequested(`<domain><memory model="virtio-mem"><target><requested></requested></target></memory></domain>`) != nil {
		t.Fatal("guest memory was marked as a memory device")
	}
	if memoryDevicesWithoutRequested("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if memoryDevicesWithoutRequested("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingMemoryDeviceRequested(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryDeviceRequests": []missingMemoryDeviceRequest{{Model: "virtio-mem"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicerequested", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存设备请求量", "requested", "非负整数", "virtio-mem", "不改内存", "data-tip", "没有写明内存设备大小", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"524288", "2.5", "/dev/"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a requested value via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicerequested", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 virtio-mem 内存设备已填写 target requested") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存设备请求量已写成非负整数") {
		t.Fatal("clear state was not rendered")
	}
}
