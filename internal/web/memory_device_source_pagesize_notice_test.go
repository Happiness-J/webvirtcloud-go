package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMemoryDevicesWithoutSourcePageSize(t *testing.T) {
	if memoryDevicesWithoutSourcePageSize(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory device was marked")
	}
	if memoryDevicesWithoutSourcePageSize(`<domain><devices><memory model="dimm"><target><size unit="KiB">524288</size></target></memory></devices></domain>`) != nil {
		t.Fatal("omitted pagesize was marked")
	}
	if memoryDevicesWithoutSourcePageSize(`<domain><devices><memory model="nvdimm"></memory></devices></domain>`) != nil {
		t.Fatal("memory without a source was marked")
	}
	for _, value := range []string{"0", "2048", " 4096 "} {
		if memoryDevicesWithoutSourcePageSize(`<domain><devices><memory model="dimm"><source><pagesize unit="KiB">`+value+`</pagesize></source></memory></devices></domain>`) != nil {
			t.Fatalf("usable pagesize %q was marked", value)
		}
	}
	blank := memoryDevicesWithoutSourcePageSize(`<domain><devices><memory model="nvdimm"><source><pagesize></pagesize></source></memory></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "nvdimm" {
		t.Fatalf("blank pagesize = %+v", blank)
	}
	padded := memoryDevicesWithoutSourcePageSize(`<domain><devices><memory model=" virtio-mem "><source><pagesize>  </pagesize></source></memory></devices></domain>`)
	if len(padded) != 1 || padded[0].Model != "virtio-mem" {
		t.Fatalf("padded pagesize = %+v", padded)
	}
	negative := memoryDevicesWithoutSourcePageSize(`<domain><devices><memory model="dimm"><source><pagesize>-1</pagesize></source></memory></devices></domain>`)
	if len(negative) != 1 || negative[0].Model != "dimm" {
		t.Fatalf("negative pagesize = %+v", negative)
	}
	fractional := memoryDevicesWithoutSourcePageSize(`<domain><devices><memory model="virtio-pmem"><source><pagesize>2.5</pagesize></source></memory></devices></domain>`)
	if len(fractional) != 1 || fractional[0].Model != "virtio-pmem" {
		t.Fatalf("fractional pagesize = %+v", fractional)
	}
	text := memoryDevicesWithoutSourcePageSize(`<domain><devices><memory model="nvdimm"><source><pagesize>big</pagesize></source></memory></devices></domain>`)
	if len(text) != 1 || text[0].Model != "nvdimm" {
		t.Fatalf("text pagesize = %+v", text)
	}
	unnamed := memoryDevicesWithoutSourcePageSize(`<domain><devices><memory><source><pagesize></pagesize></source></memory></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := memoryDevicesWithoutSourcePageSize(`<domain><devices><memory model="dimm"><source><pagesize>2048</pagesize></source></memory><memory model="nvdimm"><source><pagesize></pagesize></source></memory></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "nvdimm" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if memoryDevicesWithoutSourcePageSize(`<domain><devices><memory model="dimm"><source><nodemask>0</nodemask></source><target><size unit="KiB">4</size></target></memory></devices></domain>`) != nil {
		t.Fatal("source without pagesize was marked")
	}
	if memoryDevicesWithoutSourcePageSize(`<domain><devices><memory model="dimm" pagesize=""><target><size unit="KiB">4</size></target></memory></devices></domain>`) != nil {
		t.Fatal("pagesize attribute was marked")
	}
	if memoryDevicesWithoutSourcePageSize(`<domain><devices><memory model="dimm"><target><pagesize></pagesize></target></memory></devices></domain>`) != nil {
		t.Fatal("nested pagesize was marked")
	}
	if memoryDevicesWithoutSourcePageSize(`<domain><devices><disk device="disk"><source><pagesize></pagesize></source></disk></devices></domain>`) != nil {
		t.Fatal("disk was marked as a memory device")
	}
	if memoryDevicesWithoutSourcePageSize(`<domain><memoryBacking><hugepages><page size="2048" unit="KiB"/></hugepages></memoryBacking><devices><memory model="dimm"><target><size unit="KiB">4</size></target></memory></devices></domain>`) != nil {
		t.Fatal("guest hugepage size was marked as a memory device page size")
	}
	if memoryDevicesWithoutSourcePageSize(`<domain><memory model="dimm"><source><pagesize></pagesize></source></memory></domain>`) != nil {
		t.Fatal("guest memory was marked as a memory device")
	}
	if memoryDevicesWithoutSourcePageSize("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if memoryDevicesWithoutSourcePageSize("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingMemoryDeviceSourcePageSize(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryDeviceSourcePageSizes": []missingMemoryDeviceSourcePageSize{{Model: "dimm"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicesourcepagesize", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存设备源页大小", "pagesize", "不改内存", "data-tip", "没有写明内存设备大小", "dimm", "未写型号", "非负整数"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"2048", "-1", "<pagesize></pagesize>"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a page size via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicesourcepagesize", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些内存设备已填写 source pagesize") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存设备源页大小已写成非负整数，没有填写 pagesize，没有内存设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
