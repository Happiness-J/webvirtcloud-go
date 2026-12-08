package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMemoryDevicesWithoutTargetNode(t *testing.T) {
	if memoryDevicesWithoutTargetNode(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory device was marked")
	}
	missing := memoryDevicesWithoutTargetNode(`<domain><devices><memory model="dimm"><target><size unit="KiB">524288</size></target></memory></devices></domain>`)
	if len(missing) != 1 || missing[0].Model != "dimm" {
		t.Fatal("memory device without a target node was not marked")
	}
	blank := memoryDevicesWithoutTargetNode(`<domain><devices><memory model="nvdimm"><target><node>  </node></target></memory></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "nvdimm" {
		t.Fatal("blank target node was not marked")
	}
	unnamed := memoryDevicesWithoutTargetNode(`<domain><devices><memory></memory></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatal("memory device without a model or target node was not marked")
	}
	if memoryDevicesWithoutTargetNode(`<domain><devices><memory model="virtio-mem"><target><node>0</node></target></memory></devices></domain>`) != nil {
		t.Fatal("memory device with a target node was marked")
	}
	mixed := memoryDevicesWithoutTargetNode(`<domain><devices><memory model="dimm"><target><node>0</node></target></memory><memory model="virtio-pmem"></memory></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "virtio-pmem" {
		t.Fatal("one unset target node among named nodes was not marked")
	}
	if memoryDevicesWithoutTargetNode(`<domain><memoryBacking><source type="memfd"/></memoryBacking></domain>`) != nil {
		t.Fatal("memory backing source was marked")
	}
	if memoryDevicesWithoutTargetNode(`<domain><devices><memballoon model="virtio"/></devices></domain>`) != nil {
		t.Fatal("memory balloon was marked")
	}
	if memoryDevicesWithoutTargetNode("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if memoryDevicesWithoutTargetNode("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingMemoryTargetNode(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryTargetNodes": []missingMemoryTargetNode{{Model: "dimm"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorytargetnode", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存设备目标节点", "target node", "不改内存", "data-tip", "没有写明内存设备型号", "dimm", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorytargetnode", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些内存设备没有填写 target node") {
		t.Fatal("empty data rendered the missing notice")
	}
}
