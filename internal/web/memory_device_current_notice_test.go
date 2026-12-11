package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMemoryDevicesWithoutCurrent(t *testing.T) {
	if memoryDevicesWithoutCurrent(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory device was marked")
	}
	if memoryDevicesWithoutCurrent(`<domain><devices><memory model="virtio-mem"><target><size unit="KiB">524288</size></target></memory></devices></domain>`) != nil {
		t.Fatal("omitted current was marked")
	}
	if memoryDevicesWithoutCurrent(`<domain><devices><memory model="virtio-mem"></memory></devices></domain>`) != nil {
		t.Fatal("virtio-mem without a target was marked")
	}
	for _, value := range []string{"0", "524288", " 1048576 "} {
		if memoryDevicesWithoutCurrent(`<domain><devices><memory model="virtio-mem"><target><size unit="KiB">524288</size><current>`+value+`</current></target></memory></devices></domain>`) != nil {
			t.Fatalf("usable current %q was marked", value)
		}
	}
	blank := memoryDevicesWithoutCurrent(`<domain><devices><memory model="virtio-mem"><target><current></current></target></memory></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio-mem" {
		t.Fatalf("blank current = %+v", blank)
	}
	padded := memoryDevicesWithoutCurrent(`<domain><devices><memory model=" virtio-mem "><target><current>  </current></target></memory></devices></domain>`)
	if len(padded) != 1 || padded[0].Model != "virtio-mem" {
		t.Fatalf("padded current = %+v", padded)
	}
	negative := memoryDevicesWithoutCurrent(`<domain><devices><memory model="virtio-mem"><target><current>-1</current></target></memory></devices></domain>`)
	if len(negative) != 1 || negative[0].Model != "virtio-mem" {
		t.Fatalf("negative current = %+v", negative)
	}
	fractional := memoryDevicesWithoutCurrent(`<domain><devices><memory model="virtio-mem"><target><current>2.5</current></target></memory></devices></domain>`)
	if len(fractional) != 1 {
		t.Fatalf("fractional current = %+v", fractional)
	}
	text := memoryDevicesWithoutCurrent(`<domain><devices><memory model="virtio-mem"><target><current>big</current></target></memory></devices></domain>`)
	if len(text) != 1 {
		t.Fatalf("text current = %+v", text)
	}
	if memoryDevicesWithoutCurrent(`<domain><devices><memory model="dimm"><target><current></current></target></memory></devices></domain>`) != nil {
		t.Fatal("dimm current was marked")
	}
	if memoryDevicesWithoutCurrent(`<domain><devices><memory model="virtio-pmem"><target><current>nope</current></target></memory></devices></domain>`) != nil {
		t.Fatal("virtio-pmem current was marked")
	}
	mixed := memoryDevicesWithoutCurrent(`<domain><devices><memory model="virtio-mem"><target><current>524288</current></target></memory><memory model="dimm"><target><current></current></target></memory><memory model="virtio-mem"><target><current></current></target></memory></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "virtio-mem" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if memoryDevicesWithoutCurrent(`<domain><devices><disk device="disk"><driver discard="unmap"/></disk></devices></domain>`) != nil {
		t.Fatal("disk was marked as a memory device")
	}
	if memoryDevicesWithoutCurrent(`<domain><memory model="virtio-mem"><target><current></current></target></memory></domain>`) != nil {
		t.Fatal("guest memory was marked as a memory device")
	}
	if memoryDevicesWithoutCurrent("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if memoryDevicesWithoutCurrent("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingMemoryDeviceCurrent(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryDeviceCurrents": []missingMemoryDeviceCurrent{{Model: "virtio-mem"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicecurrent", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存设备当前量", "current", "非负整数", "virtio-mem", "不改内存", "data-tip", "没有写明内存设备大小", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"524288", "2.5", "/dev/"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a current value via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicecurrent", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 virtio-mem 内存设备已填写 target current") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存设备当前量已写成非负整数") {
		t.Fatal("clear state was not rendered")
	}
}
