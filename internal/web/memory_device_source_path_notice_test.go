package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMemoryDevicesWithoutSourcePath(t *testing.T) {
	if memoryDevicesWithoutSourcePath(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory device was marked")
	}
	if memoryDevicesWithoutSourcePath(`<domain><devices><memory model="nvdimm"><target><size unit="KiB">524288</size></target></memory></devices></domain>`) != nil {
		t.Fatal("omitted source was marked")
	}
	if memoryDevicesWithoutSourcePath(`<domain><devices><memory model="nvdimm"><source><nodemask>1</nodemask></source></memory></devices></domain>`) != nil {
		t.Fatal("omitted path was marked")
	}
	for _, value := range []string{"/var/lib/libvirt/nvram/guest", "/dev/pmem0"} {
		if memoryDevicesWithoutSourcePath(`<domain><devices><memory model="nvdimm"><source><path>`+value+`</path></source></memory></devices></domain>`) != nil {
			t.Fatalf("absolute path %q was marked", value)
		}
	}
	blank := memoryDevicesWithoutSourcePath(`<domain><devices><memory model="nvdimm"><source><path></path></source></memory></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "nvdimm" {
		t.Fatalf("blank path = %+v", blank)
	}
	padded := memoryDevicesWithoutSourcePath(`<domain><devices><memory model=" virtio-pmem "><source><path>  </path></source></memory></devices></domain>`)
	if len(padded) != 1 || padded[0].Model != "virtio-pmem" {
		t.Fatalf("padded path = %+v", padded)
	}
	relative := memoryDevicesWithoutSourcePath(`<domain><devices><memory model="nvdimm"><source><path>guest.nvdimm</path></source></memory></devices></domain>`)
	if len(relative) != 1 || relative[0].Model != "nvdimm" {
		t.Fatalf("relative path = %+v", relative)
	}
	paddedAbs := memoryDevicesWithoutSourcePath(`<domain><devices><memory model="virtio-pmem"><source><path> /dev/pmem0 </path></source></memory></devices></domain>`)
	if len(paddedAbs) != 1 || paddedAbs[0].Model != "virtio-pmem" {
		t.Fatalf("padded absolute path = %+v", paddedAbs)
	}
	unnamed := memoryDevicesWithoutSourcePath(`<domain><devices><memory><source><path></path></source></memory></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := memoryDevicesWithoutSourcePath(`<domain><devices><memory model="nvdimm"><source><path>/dev/pmem0</path></source></memory><memory model="virtio-pmem"><source><path></path></source></memory></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "virtio-pmem" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if memoryDevicesWithoutSourcePath(`<domain><devices><memory model="nvdimm"><source><nodemask>1</nodemask></source><target><size unit="KiB">4</size></target></memory></devices></domain>`) != nil {
		t.Fatal("source node was treated as path")
	}
	if memoryDevicesWithoutSourcePath(`<domain><devices><memory model="nvdimm" path=""><target><size unit="KiB">4</size></target></memory></devices></domain>`) != nil {
		t.Fatal("path attribute was marked")
	}
	if memoryDevicesWithoutSourcePath(`<domain><devices><memory model="nvdimm"><target><path></path></target></memory></devices></domain>`) != nil {
		t.Fatal("nested path was marked")
	}
	if memoryDevicesWithoutSourcePath(`<domain><devices><disk device="disk"><source><path></path></source></disk></devices></domain>`) != nil {
		t.Fatal("disk was marked as a memory device")
	}
	if memoryDevicesWithoutSourcePath(`<domain><memory model="nvdimm"><source><path></path></source></memory></domain>`) != nil {
		t.Fatal("guest memory was marked as a memory device")
	}
	if memoryDevicesWithoutSourcePath("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if memoryDevicesWithoutSourcePath("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingMemoryDeviceSourcePath(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryDeviceSourcePaths": []missingMemoryDeviceSourcePath{{Model: "nvdimm"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicesourcepath", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存设备源路径", "path", "不改内存", "不显示路径", "data-tip", "没有写明内存设备源节点", "nvdimm", "未写型号", "绝对路径"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"/dev/pmem0", "guest.nvdimm", "<path></path>"} {
		if strings.Contains(body, secret) {
			t.Fatalf("notice leaked %s", secret)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicesourcepath", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些内存设备已填写 source path") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存设备源路径已写成绝对路径，没有填写 path，没有内存设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
