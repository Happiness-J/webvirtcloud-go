package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMemoryDevicesWithoutDiscard(t *testing.T) {
	if memoryDevicesWithoutDiscard(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory device was marked")
	}
	if memoryDevicesWithoutDiscard(`<domain><devices><memory model="dimm"><target><size unit="KiB">524288</size></target></memory></devices></domain>`) != nil {
		t.Fatal("omitted discard was marked")
	}
	for _, value := range []string{"yes", "no", " YES ", " No "} {
		if memoryDevicesWithoutDiscard(`<domain><devices><memory model="dimm" discard="`+value+`"><target><size unit="KiB">4</size></target></memory></devices></domain>`) != nil {
			t.Fatalf("usable discard %q was marked", value)
		}
	}
	blank := memoryDevicesWithoutDiscard(`<domain><devices><memory model="nvdimm" discard=""></memory></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "nvdimm" {
		t.Fatalf("blank discard = %+v", blank)
	}
	padded := memoryDevicesWithoutDiscard(`<domain><devices><memory model="virtio-mem" discard="  "></memory></devices></domain>`)
	if len(padded) != 1 || padded[0].Model != "virtio-mem" {
		t.Fatalf("padded discard = %+v", padded)
	}
	unknown := memoryDevicesWithoutDiscard(`<domain><devices><memory model="dimm" discard="on"></memory></devices></domain>`)
	if len(unknown) != 1 || unknown[0].Model != "dimm" {
		t.Fatalf("unknown discard = %+v", unknown)
	}
	unnamed := memoryDevicesWithoutDiscard(`<domain><devices><memory discard="maybe"></memory></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := memoryDevicesWithoutDiscard(`<domain><devices><memory model="dimm" discard="yes"></memory><memory model="virtio-pmem" discard="unmap"></memory></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "virtio-pmem" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if memoryDevicesWithoutDiscard(`<domain><devices><disk device="disk"><driver discard="unmap"/></disk></devices></domain>`) != nil {
		t.Fatal("disk discard was marked as a memory device")
	}
	if memoryDevicesWithoutDiscard(`<domain><devices><memory model="dimm"><target discard="on"><size unit="KiB">4</size></target></memory></devices></domain>`) != nil {
		t.Fatal("nested discard was marked")
	}
	if memoryDevicesWithoutDiscard(`<domain><memory discard="on">1048576</memory></domain>`) != nil {
		t.Fatal("guest memory was marked as a memory device")
	}
	if memoryDevicesWithoutDiscard("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if memoryDevicesWithoutDiscard("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingMemoryDeviceDiscard(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryDeviceDiscards": []missingMemoryDeviceDiscard{{Model: "dimm"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicediscard", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存设备丢弃", "discard", "yes", "no", "不改内存", "data-tip", "没有写明内存设备大小", "dimm", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicediscard", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些内存设备已填写 discard") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存设备丢弃已写成 yes 或 no") {
		t.Fatal("clear state was not rendered")
	}
}
