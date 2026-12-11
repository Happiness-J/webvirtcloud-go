package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMemoryDevicesWithoutPMEM(t *testing.T) {
	if memoryDevicesWithoutPMEM(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory device was marked")
	}
	if memoryDevicesWithoutPMEM(`<domain><devices><memory model="nvdimm"><source><path>/dev/pmem0</path></source></memory></devices></domain>`) != nil {
		t.Fatal("omitted pmem was marked")
	}
	if memoryDevicesWithoutPMEM(`<domain><devices><memory model="nvdimm"><source><path>/dev/pmem0</path><pmem></pmem></source></memory></devices></domain>`) != nil {
		t.Fatal("empty pmem was marked")
	}
	if memoryDevicesWithoutPMEM(`<domain><devices><memory model="virtio-pmem"><source><pmem/></source></memory></devices></domain>`) != nil {
		t.Fatal("self-closing pmem was marked")
	}
	text := memoryDevicesWithoutPMEM(`<domain><devices><memory model="nvdimm"><source><pmem>yes</pmem></source></memory></devices></domain>`)
	if len(text) != 1 || text[0].Model != "nvdimm" {
		t.Fatalf("text pmem = %+v", text)
	}
	child := memoryDevicesWithoutPMEM(`<domain><devices><memory model=" NVDIMM "><source><pmem><path>1</path></pmem></source></memory></devices></domain>`)
	if len(child) != 1 || child[0].Model != "NVDIMM" {
		t.Fatalf("child pmem = %+v", child)
	}
	spaces := memoryDevicesWithoutPMEM(`<domain><devices><memory model="virtio-pmem"><source><pmem>  </pmem></source></memory></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "virtio-pmem" {
		t.Fatalf("space pmem = %+v", spaces)
	}
	unnamed := memoryDevicesWithoutPMEM(`<domain><devices><memory><source><pmem>yes</pmem></source></memory></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := memoryDevicesWithoutPMEM(`<domain><devices><memory model="nvdimm"><source><pmem></pmem></source></memory><memory model="virtio-pmem"><source><pmem>yes</pmem></source></memory><memory model="dimm"><source><path>/dev/pmem0</path></source></memory></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "virtio-pmem" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if memoryDevicesWithoutPMEM(`<domain><devices><memory model="nvdimm"><source><path></path></source></memory></devices></domain>`) != nil {
		t.Fatal("source path was treated as pmem")
	}
	if memoryDevicesWithoutPMEM(`<domain><devices><memory model="nvdimm"><source><path><pmem>yes</pmem></path></source></memory></devices></domain>`) != nil {
		t.Fatal("nested pmem was treated as the source pmem")
	}
	if memoryDevicesWithoutPMEM(`<domain><devices><disk device="disk"><source><pmem>yes</pmem></source></disk></devices></domain>`) != nil {
		t.Fatal("disk was marked as a memory device")
	}
	if memoryDevicesWithoutPMEM(`<domain><memory unit="KiB"><source><pmem>yes</pmem></source></memory></domain>`) != nil {
		t.Fatal("guest memory was marked as a memory device")
	}
	if memoryDevicesWithoutPMEM("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if memoryDevicesWithoutPMEM("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingMemoryDevicePMEM(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryDevicePMEMs": []missingMemoryDevicePMEM{{Model: "nvdimm"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicepmem", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存设备持久标志", "source pmem", "不改内存", "data-tip", "没有写明内存设备源路径", "nvdimm", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, ">yes<") || strings.Contains(body, "/dev/") {
		t.Fatal("element content was rendered")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicepmem", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些内存设备已填写 source pmem") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存设备持久标志已是空元素，没有填写 pmem，没有内存设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
