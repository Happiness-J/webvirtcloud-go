package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMemoryDevicesWithoutSourceNodeFormat(t *testing.T) {
	if memoryDevicesWithoutSourceNodeFormat(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory device was marked")
	}
	if memoryDevicesWithoutSourceNodeFormat(`<domain><devices><memory model="dimm"><target><node>0</node><size unit="KiB">524288</size></target></memory></devices></domain>`) != nil {
		t.Fatal("omitted nodemask was marked")
	}
	if memoryDevicesWithoutSourceNodeFormat(`<domain><devices><memory model="nvdimm"></memory></devices></domain>`) != nil {
		t.Fatal("memory without a source was marked")
	}
	for _, value := range []string{"0", "12", "0-1", "0,2,5", " 1-3 ", "1-3,5,8-11", "^1", "^0-3", "0,^2,4-6", " 0 , ^1-2 , 8 "} {
		if memoryDevicesWithoutSourceNodeFormat(`<domain><devices><memory model="dimm"><source><nodemask>`+value+`</nodemask></source></memory></devices></domain>`) != nil {
			t.Fatalf("usable nodemask %q was marked", value)
		}
	}
	blank := memoryDevicesWithoutSourceNodeFormat(`<domain><devices><memory model="nvdimm"><source><nodemask></nodemask></source></memory></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "nvdimm" {
		t.Fatalf("blank nodemask = %+v", blank)
	}
	padded := memoryDevicesWithoutSourceNodeFormat(`<domain><devices><memory model=" virtio-mem "><source><nodemask>  </nodemask></source></memory></devices></domain>`)
	if len(padded) != 1 || padded[0].Model != "virtio-mem" {
		t.Fatalf("padded nodemask = %+v", padded)
	}
	for _, value := range []string{"a", "1-", "-1", "1--2", "1-2-3", "^", "0,,1", "0, ,1", "1.5", "+1", "0-^1", "^1,a"} {
		got := memoryDevicesWithoutSourceNodeFormat(`<domain><devices><memory model="dimm"><source><nodemask>` + value + `</nodemask></source></memory></devices></domain>`)
		if len(got) != 1 || got[0].Model != "dimm" {
			t.Fatalf("unusable nodemask %q = %+v", value, got)
		}
	}
	unnamed := memoryDevicesWithoutSourceNodeFormat(`<domain><devices><memory><source><nodemask>node</nodemask></source></memory></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := memoryDevicesWithoutSourceNodeFormat(`<domain><devices><memory model="dimm"><source><nodemask>0-1,^3</nodemask></source></memory><memory model="nvdimm"><source><nodemask>bad</nodemask></source></memory></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "nvdimm" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if memoryDevicesWithoutSourceNodeFormat(`<domain><devices><memory model="dimm"><source><pagesize unit="KiB">2048</pagesize></source><target><node>1</node></target></memory></devices></domain>`) != nil {
		t.Fatal("source without nodemask was marked")
	}
	if memoryDevicesWithoutSourceNodeFormat(`<domain><devices><memory model="dimm" nodemask="bad"><target><node>0</node></target></memory></devices></domain>`) != nil {
		t.Fatal("nodemask attribute was marked")
	}
	if memoryDevicesWithoutSourceNodeFormat(`<domain><devices><memory model="dimm"><target><nodemask>bad</nodemask><node>0</node></target></memory></devices></domain>`) != nil {
		t.Fatal("nested nodemask was marked")
	}
	if memoryDevicesWithoutSourceNodeFormat(`<domain><devices><disk device="disk"><source><nodemask>bad</nodemask></source></disk></devices></domain>`) != nil {
		t.Fatal("disk was marked as a memory device")
	}
	if memoryDevicesWithoutSourceNodeFormat(`<domain><numatune><memory mode="strict" nodeset="bad"/></numatune><devices><memory model="dimm"><target><node>0</node></target></memory></devices></domain>`) != nil {
		t.Fatal("guest numatune was marked as a memory device source node format")
	}
	if memoryDevicesWithoutSourceNodeFormat(`<domain><memory model="dimm"><source><nodemask>bad</nodemask></source></memory></domain>`) != nil {
		t.Fatal("guest memory was marked as a memory device")
	}
	if memoryDevicesWithoutSourceNodeFormat("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if memoryDevicesWithoutSourceNodeFormat("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingMemoryDeviceSourceNodeFormat(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryDeviceSourceNodeFormats": []missingMemoryDeviceSourceNodeFormat{{Model: "dimm"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicesourcenodeformat", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存设备源节点格式", "nodemask", "不改内存", "不显示节点集", "data-tip", "没有写明内存设备源节点", "dimm", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"0-1", "1-3,^5", "<nodemask>bad</nodemask>"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a node set via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicesourcenodeformat", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些内存设备已填写 source nodemask") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存设备源节点格式已填写，没有填写 nodemask，没有内存设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
