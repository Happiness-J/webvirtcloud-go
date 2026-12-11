package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMemoryDevicesWithoutAlignUnit(t *testing.T) {
	if memoryDevicesWithoutAlignUnit(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory device was marked")
	}
	if memoryDevicesWithoutAlignUnit(`<domain><devices><memory model="nvdimm"><target><size unit="KiB">524288</size></target></memory></devices></domain>`) != nil {
		t.Fatal("memory device without alignsize was marked")
	}
	if memoryDevicesWithoutAlignUnit(`<domain><devices><memory model="nvdimm"><source><alignsize>2048</alignsize></source></memory></devices></domain>`) != nil {
		t.Fatal("omitted unit was marked")
	}
	if memoryDevicesWithoutAlignUnit(`<domain><devices><memory model="nvdimm"><source><pagesize unit="pages">2048</pagesize></source></memory></devices></domain>`) != nil {
		t.Fatal("source page size unit was treated as the alignment unit")
	}
	blank := memoryDevicesWithoutAlignUnit(`<domain><devices><memory model="nvdimm"><source><alignsize unit="">2048</alignsize></source></memory></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "nvdimm" {
		t.Fatalf("blank unit = %+v", blank)
	}
	padded := memoryDevicesWithoutAlignUnit(`<domain><devices><memory model=" virtio-pmem "><source><alignsize unit="  ">2048</alignsize></source></memory></devices></domain>`)
	if len(padded) != 1 || padded[0].Model != "virtio-pmem" {
		t.Fatalf("padded unit = %+v", padded)
	}
	for _, value := range []string{"pages", "byte", "kibibytes", "Mi", "0"} {
		got := memoryDevicesWithoutAlignUnit(`<domain><devices><memory model="nvdimm"><source><alignsize unit="` + value + `">2048</alignsize></source></memory></devices></domain>`)
		if len(got) != 1 || got[0].Model != "nvdimm" {
			t.Fatalf("unknown unit %q = %+v", value, got)
		}
	}
	for _, value := range []string{"b", "bytes", "KB", "K", "KiB", "MB", "M", "MiB", "GB", "G", "GiB", "TB", "T", "TiB", "PB", "P", "PiB", "EB", "E", "EiB", " mib "} {
		if memoryDevicesWithoutAlignUnit(`<domain><devices><memory model="nvdimm"><source><alignsize unit="`+value+`">2048</alignsize></source></memory></devices></domain>`) != nil {
			t.Fatalf("known unit %q was marked", value)
		}
	}
	unnamed := memoryDevicesWithoutAlignUnit(`<domain><devices><memory><source><alignsize unit="pages"></alignsize></source></memory></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := memoryDevicesWithoutAlignUnit(`<domain><devices><memory model="nvdimm"><source><alignsize unit="KiB">2048</alignsize></source></memory><memory model="virtio-pmem"><source><alignsize unit="pages">2048</alignsize></source></memory></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "virtio-pmem" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if memoryDevicesWithoutAlignUnit(`<domain><devices><memory model="nvdimm"><source><pagesize unit="pages">2048</pagesize></source><target><size unit="KiB">4</size></target></memory></devices></domain>`) != nil {
		t.Fatal("source page size was treated as alignsize")
	}
	if memoryDevicesWithoutAlignUnit(`<domain><devices><memory model="nvdimm" unit="pages"><source><alignsize>2048</alignsize></source></memory></devices></domain>`) != nil {
		t.Fatal("device unit was marked")
	}
	if memoryDevicesWithoutAlignUnit(`<domain><devices><memory model="nvdimm"><target><alignsize unit="pages">2048</alignsize></target></memory></devices></domain>`) != nil {
		t.Fatal("nested alignsize unit was marked")
	}
	if memoryDevicesWithoutAlignUnit(`<domain><devices><disk device="disk"><source><alignsize unit="pages">2048</alignsize></source></disk></devices></domain>`) != nil {
		t.Fatal("disk was marked as a memory device")
	}
	if memoryDevicesWithoutAlignUnit(`<domain><memory model="nvdimm"><source><alignsize unit="pages">2048</alignsize></source></memory></domain>`) != nil {
		t.Fatal("guest memory was marked as a memory device")
	}
	if memoryDevicesWithoutAlignUnit("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if memoryDevicesWithoutAlignUnit("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingMemoryDeviceAlignUnit(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryDeviceAlignUnits": []missingMemoryDeviceAlignUnit{{Model: "nvdimm"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicealignunit", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存设备对齐单位", "alignsize", "KiB", "EiB", "不改内存", "data-tip", "没有写明内存设备对齐大小", "nvdimm", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"pages", "2048", `unit=""`} {
		if strings.Contains(body, secret) {
			t.Fatalf("notice leaked %s", secret)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicealignunit", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些内存设备已填写 source alignsize") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存设备对齐单位已写成已知容量单位，没有填写 unit，没有内存设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
