package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMemoryDevicesWithoutSourceNode(t *testing.T) {
	if memoryDevicesWithoutSourceNode(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory device was marked")
	}
	if memoryDevicesWithoutSourceNode(`<domain><devices><memory model="dimm"><target><node>0</node><size unit="KiB">524288</size></target></memory></devices></domain>`) != nil {
		t.Fatal("omitted nodemask was marked")
	}
	if memoryDevicesWithoutSourceNode(`<domain><devices><memory model="nvdimm"></memory></devices></domain>`) != nil {
		t.Fatal("memory without a source was marked")
	}
	for _, value := range []string{"0", "0-1", "0,2,5", " 1-3 ", "1-3,5,8-11"} {
		if memoryDevicesWithoutSourceNode(`<domain><devices><memory model="dimm"><source><nodemask>`+value+`</nodemask></source></memory></devices></domain>`) != nil {
			t.Fatalf("filled nodemask %q was marked", value)
		}
	}
	blank := memoryDevicesWithoutSourceNode(`<domain><devices><memory model="nvdimm"><source><nodemask></nodemask></source></memory></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "nvdimm" {
		t.Fatalf("blank nodemask = %+v", blank)
	}
	padded := memoryDevicesWithoutSourceNode(`<domain><devices><memory model=" virtio-mem "><source><nodemask>  </nodemask></source></memory></devices></domain>`)
	if len(padded) != 1 || padded[0].Model != "virtio-mem" {
		t.Fatalf("padded nodemask = %+v", padded)
	}
	unnamed := memoryDevicesWithoutSourceNode(`<domain><devices><memory><source><nodemask></nodemask></source></memory></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := memoryDevicesWithoutSourceNode(`<domain><devices><memory model="dimm"><source><nodemask>0</nodemask></source></memory><memory model="nvdimm"><source><nodemask></nodemask></source></memory></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "nvdimm" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if memoryDevicesWithoutSourceNode(`<domain><devices><memory model="dimm"><source><pagesize unit="KiB">2048</pagesize></source><target><node>1</node></target></memory></devices></domain>`) != nil {
		t.Fatal("source without nodemask was marked")
	}
	if memoryDevicesWithoutSourceNode(`<domain><devices><memory model="dimm" nodemask=""><target><node>0</node></target></memory></devices></domain>`) != nil {
		t.Fatal("nodemask attribute was marked")
	}
	if memoryDevicesWithoutSourceNode(`<domain><devices><memory model="dimm"><target><nodemask></nodemask><node>0</node></target></memory></devices></domain>`) != nil {
		t.Fatal("nested nodemask was marked")
	}
	if memoryDevicesWithoutSourceNode(`<domain><devices><disk device="disk"><source><nodemask></nodemask></source></disk></devices></domain>`) != nil {
		t.Fatal("disk was marked as a memory device")
	}
	if memoryDevicesWithoutSourceNode(`<domain><numatune><memory mode="strict" nodeset="0"/></numatune><devices><memory model="dimm"><target><node>0</node></target></memory></devices></domain>`) != nil {
		t.Fatal("guest numatune was marked as a memory device source node")
	}
	if memoryDevicesWithoutSourceNode(`<domain><memory model="dimm"><source><nodemask></nodemask></source></memory></domain>`) != nil {
		t.Fatal("guest memory was marked as a memory device")
	}
	if memoryDevicesWithoutSourceNode("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if memoryDevicesWithoutSourceNode("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingMemoryDeviceSourceNode(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryDeviceSourceNodes": []missingMemoryDeviceSourceNode{{Model: "dimm"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicesourcenode", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存设备源节点", "nodemask", "不改内存", "data-tip", "没有写明内存设备目标节点", "dimm", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"0-1", "1-3,5", "<nodemask></nodemask>"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a nodemask via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicesourcenode", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些内存设备已填写 source nodemask") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存设备源节点已填写，没有填写 nodemask，没有内存设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
