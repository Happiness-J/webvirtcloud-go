package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMemoryDevicesWithoutAlignSize(t *testing.T) {
	if memoryDevicesWithoutAlignSize(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory device was marked")
	}
	if memoryDevicesWithoutAlignSize(`<domain><devices><memory model="nvdimm"><target><size unit="KiB">524288</size></target></memory></devices></domain>`) != nil {
		t.Fatal("omitted source was marked")
	}
	if memoryDevicesWithoutAlignSize(`<domain><devices><memory model="nvdimm"><source><pagesize unit="KiB">2048</pagesize></source></memory></devices></domain>`) != nil {
		t.Fatal("omitted alignsize was marked")
	}
	for _, value := range []string{"0", "2048", " 4096 "} {
		if memoryDevicesWithoutAlignSize(`<domain><devices><memory model="nvdimm"><source><alignsize unit="KiB">`+value+`</alignsize></source></memory></devices></domain>`) != nil {
			t.Fatalf("usable alignsize %q was marked", value)
		}
	}
	blank := memoryDevicesWithoutAlignSize(`<domain><devices><memory model="nvdimm"><source><alignsize></alignsize></source></memory></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "nvdimm" {
		t.Fatalf("blank alignsize = %+v", blank)
	}
	padded := memoryDevicesWithoutAlignSize(`<domain><devices><memory model=" virtio-pmem "><source><alignsize>  </alignsize></source></memory></devices></domain>`)
	if len(padded) != 1 || padded[0].Model != "virtio-pmem" {
		t.Fatalf("padded alignsize = %+v", padded)
	}
	negative := memoryDevicesWithoutAlignSize(`<domain><devices><memory model="nvdimm"><source><alignsize>-1</alignsize></source></memory></devices></domain>`)
	if len(negative) != 1 || negative[0].Model != "nvdimm" {
		t.Fatalf("negative alignsize = %+v", negative)
	}
	fractional := memoryDevicesWithoutAlignSize(`<domain><devices><memory model="virtio-pmem"><source><alignsize>2.5</alignsize></source></memory></devices></domain>`)
	if len(fractional) != 1 || fractional[0].Model != "virtio-pmem" {
		t.Fatalf("fractional alignsize = %+v", fractional)
	}
	text := memoryDevicesWithoutAlignSize(`<domain><devices><memory model="nvdimm"><source><alignsize>big</alignsize></source></memory></devices></domain>`)
	if len(text) != 1 || text[0].Model != "nvdimm" {
		t.Fatalf("text alignsize = %+v", text)
	}
	unnamed := memoryDevicesWithoutAlignSize(`<domain><devices><memory><source><alignsize></alignsize></source></memory></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := memoryDevicesWithoutAlignSize(`<domain><devices><memory model="nvdimm"><source><alignsize>2048</alignsize></source></memory><memory model="virtio-pmem"><source><alignsize></alignsize></source></memory></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "virtio-pmem" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if memoryDevicesWithoutAlignSize(`<domain><devices><memory model="nvdimm"><source><pagesize unit="KiB">2048</pagesize></source><target><size unit="KiB">4</size></target></memory></devices></domain>`) != nil {
		t.Fatal("source page size was treated as alignsize")
	}
	if memoryDevicesWithoutAlignSize(`<domain><devices><memory model="nvdimm" alignsize=""><target><size unit="KiB">4</size></target></memory></devices></domain>`) != nil {
		t.Fatal("alignsize attribute was marked")
	}
	if memoryDevicesWithoutAlignSize(`<domain><devices><memory model="nvdimm"><target><alignsize></alignsize></target></memory></devices></domain>`) != nil {
		t.Fatal("nested alignsize was marked")
	}
	if memoryDevicesWithoutAlignSize(`<domain><devices><disk device="disk"><source><alignsize></alignsize></source></disk></devices></domain>`) != nil {
		t.Fatal("disk was marked as a memory device")
	}
	if memoryDevicesWithoutAlignSize(`<domain><memory model="nvdimm"><source><alignsize></alignsize></source></memory></domain>`) != nil {
		t.Fatal("guest memory was marked as a memory device")
	}
	if memoryDevicesWithoutAlignSize("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if memoryDevicesWithoutAlignSize("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingMemoryDeviceAlignSize(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryDeviceAlignSizes": []missingMemoryDeviceAlignSize{{Model: "nvdimm"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicealignsize", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存设备对齐大小", "alignsize", "不改内存", "data-tip", "没有写明内存设备源页大小", "nvdimm", "未写型号", "非负整数"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"2048", "-1", "<alignsize></alignsize>"} {
		if strings.Contains(body, secret) {
			t.Fatalf("notice leaked %s", secret)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicealignsize", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些内存设备已填写 source alignsize") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存设备对齐大小已写成非负整数，没有填写 alignsize，没有内存设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
