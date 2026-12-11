package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMemoryDevicesWithoutBlock(t *testing.T) {
	if memoryDevicesWithoutBlock(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory device was marked")
	}
	if memoryDevicesWithoutBlock(`<domain><devices><memory model="virtio-mem"><target><size unit="KiB">524288</size></target></memory></devices></domain>`) != nil {
		t.Fatal("omitted block was marked")
	}
	if memoryDevicesWithoutBlock(`<domain><devices><memory model="virtio-mem"></memory></devices></domain>`) != nil {
		t.Fatal("virtio-mem without a target was marked")
	}
	for _, value := range []string{"0", "2048", " 4096 "} {
		if memoryDevicesWithoutBlock(`<domain><devices><memory model="virtio-mem"><target><size unit="KiB">524288</size><block>`+value+`</block></target></memory></devices></domain>`) != nil {
			t.Fatalf("usable block %q was marked", value)
		}
	}
	blank := memoryDevicesWithoutBlock(`<domain><devices><memory model="virtio-mem"><target><block></block></target></memory></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio-mem" {
		t.Fatalf("blank block = %+v", blank)
	}
	padded := memoryDevicesWithoutBlock(`<domain><devices><memory model=" virtio-mem "><target><block>  </block></target></memory></devices></domain>`)
	if len(padded) != 1 || padded[0].Model != "virtio-mem" {
		t.Fatalf("padded block = %+v", padded)
	}
	negative := memoryDevicesWithoutBlock(`<domain><devices><memory model="virtio-mem"><target><block>-1</block></target></memory></devices></domain>`)
	if len(negative) != 1 || negative[0].Model != "virtio-mem" {
		t.Fatalf("negative block = %+v", negative)
	}
	fractional := memoryDevicesWithoutBlock(`<domain><devices><memory model="virtio-mem"><target><block>2.5</block></target></memory></devices></domain>`)
	if len(fractional) != 1 {
		t.Fatalf("fractional block = %+v", fractional)
	}
	text := memoryDevicesWithoutBlock(`<domain><devices><memory model="virtio-mem"><target><block>big</block></target></memory></devices></domain>`)
	if len(text) != 1 {
		t.Fatalf("text block = %+v", text)
	}
	if memoryDevicesWithoutBlock(`<domain><devices><memory model="dimm"><target><block></block></target></memory></devices></domain>`) != nil {
		t.Fatal("dimm block was marked")
	}
	if memoryDevicesWithoutBlock(`<domain><devices><memory model="virtio-pmem"><target><block>nope</block></target></memory></devices></domain>`) != nil {
		t.Fatal("virtio-pmem block was marked")
	}
	mixed := memoryDevicesWithoutBlock(`<domain><devices><memory model="virtio-mem"><target><block>2048</block></target></memory><memory model="dimm"><target><block></block></target></memory><memory model="virtio-mem"><target><block></block></target></memory></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "virtio-mem" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if memoryDevicesWithoutBlock(`<domain><devices><disk device="disk"><driver discard="unmap"/></disk></devices></domain>`) != nil {
		t.Fatal("disk was marked as a memory device")
	}
	if memoryDevicesWithoutBlock(`<domain><memory model="virtio-mem"><target><block></block></target></memory></domain>`) != nil {
		t.Fatal("guest memory was marked as a memory device")
	}
	if memoryDevicesWithoutBlock("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if memoryDevicesWithoutBlock("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingMemoryDeviceBlock(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryDeviceBlocks": []missingMemoryDeviceBlock{{Model: "virtio-mem"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydeviceblock", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存设备块大小", "block", "非负整数", "virtio-mem", "不改内存", "data-tip", "没有写明内存设备大小", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"2048", "2.5", "/dev/"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a block value via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydeviceblock", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 virtio-mem 内存设备已填写 target block") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存设备块大小已写成非负整数") {
		t.Fatal("clear state was not rendered")
	}
}
