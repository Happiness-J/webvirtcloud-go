package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMemoryDevicesWithoutPageSizeUnit(t *testing.T) {
	if memoryDevicesWithoutPageSizeUnit(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory device was marked")
	}
	if memoryDevicesWithoutPageSizeUnit(`<domain><devices><memory model="dimm"><target><size unit="KiB">524288</size></target></memory></devices></domain>`) != nil {
		t.Fatal("memory device without pagesize was marked")
	}
	if memoryDevicesWithoutPageSizeUnit(`<domain><devices><memory model="dimm"><source><pagesize>2048</pagesize></source></memory></devices></domain>`) != nil {
		t.Fatal("omitted unit was marked")
	}
	if memoryDevicesWithoutPageSizeUnit(`<domain><devices><memory model="nvdimm"><source><alignsize unit="pages">2048</alignsize></source></memory></devices></domain>`) != nil {
		t.Fatal("alignment unit was treated as the page-size unit")
	}
	blank := memoryDevicesWithoutPageSizeUnit(`<domain><devices><memory model="dimm"><source><pagesize unit="">2048</pagesize></source></memory></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "dimm" {
		t.Fatalf("blank unit = %+v", blank)
	}
	padded := memoryDevicesWithoutPageSizeUnit(`<domain><devices><memory model=" virtio-mem "><source><pagesize unit="  ">2048</pagesize></source></memory></devices></domain>`)
	if len(padded) != 1 || padded[0].Model != "virtio-mem" {
		t.Fatalf("padded unit = %+v", padded)
	}
	for _, value := range []string{"pages", "byte", "kibibytes", "Mi", "0"} {
		got := memoryDevicesWithoutPageSizeUnit(`<domain><devices><memory model="nvdimm"><source><pagesize unit="` + value + `">2048</pagesize></source></memory></devices></domain>`)
		if len(got) != 1 || got[0].Model != "nvdimm" {
			t.Fatalf("unknown unit %q = %+v", value, got)
		}
	}
	for _, value := range []string{"b", "bytes", "KB", "K", "KiB", "MB", "M", "MiB", "GB", "G", "GiB", "TB", "T", "TiB", "PB", "P", "PiB", "EB", "E", "EiB", " mib "} {
		if memoryDevicesWithoutPageSizeUnit(`<domain><devices><memory model="dimm"><source><pagesize unit="`+value+`">2048</pagesize></source></memory></devices></domain>`) != nil {
			t.Fatalf("known unit %q was marked", value)
		}
	}
	unnamed := memoryDevicesWithoutPageSizeUnit(`<domain><devices><memory><source><pagesize unit="pages"></pagesize></source></memory></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := memoryDevicesWithoutPageSizeUnit(`<domain><devices><memory model="dimm"><source><pagesize unit="KiB">2048</pagesize></source></memory><memory model="nvdimm"><source><pagesize unit="pages">2048</pagesize></source></memory></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "nvdimm" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if memoryDevicesWithoutPageSizeUnit(`<domain><devices><memory model="nvdimm"><source><alignsize unit="pages">2048</alignsize></source><target><size unit="KiB">4</size></target></memory></devices></domain>`) != nil {
		t.Fatal("alignment size was treated as pagesize")
	}
	if memoryDevicesWithoutPageSizeUnit(`<domain><devices><memory model="dimm" unit="pages"><source><pagesize>2048</pagesize></source></memory></devices></domain>`) != nil {
		t.Fatal("device unit was marked")
	}
	if memoryDevicesWithoutPageSizeUnit(`<domain><devices><memory model="dimm"><target><pagesize unit="pages">2048</pagesize></target></memory></devices></domain>`) != nil {
		t.Fatal("nested pagesize unit was marked")
	}
	if memoryDevicesWithoutPageSizeUnit(`<domain><devices><disk device="disk"><source><pagesize unit="pages">2048</pagesize></source></disk></devices></domain>`) != nil {
		t.Fatal("disk was marked as a memory device")
	}
	if memoryDevicesWithoutPageSizeUnit(`<domain><memory model="dimm"><source><pagesize unit="pages">2048</pagesize></source></memory></domain>`) != nil {
		t.Fatal("guest memory was marked as a memory device")
	}
	if memoryDevicesWithoutPageSizeUnit("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if memoryDevicesWithoutPageSizeUnit("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingMemoryDevicePageSizeUnit(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryDevicePageSizeUnits": []missingMemoryDevicePageSizeUnit{{Model: "dimm"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicepagesizeunit", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存设备页大小单位", "pagesize", "KiB", "EiB", "不改内存", "data-tip", "没有写明内存设备源页大小", "dimm", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"kibibytes", "2048", `unit=""`} {
		if strings.Contains(body, secret) {
			t.Fatalf("notice leaked %s", secret)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicepagesizeunit", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些内存设备已填写 source pagesize") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存设备页大小单位已写成已知容量单位，没有填写 unit，没有内存设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
