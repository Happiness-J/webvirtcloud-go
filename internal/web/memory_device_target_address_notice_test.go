package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMemoryDevicesWithoutTargetAddress(t *testing.T) {
	if memoryDevicesWithoutTargetAddress(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory device was marked")
	}
	if memoryDevicesWithoutTargetAddress(`<domain><devices><memory model="dimm"><target><size unit="KiB">524288</size></target></memory></devices></domain>`) != nil {
		t.Fatal("omitted target address was marked")
	}
	if memoryDevicesWithoutTargetAddress(`<domain><devices><memory model="dimm"><target><address></address></target></memory></devices></domain>`) != nil {
		t.Fatal("omitted base was marked")
	}
	for _, value := range []string{"0", "a", "10", "0x0", "0x10000000", "0xabc"} {
		if memoryDevicesWithoutTargetAddress(`<domain><devices><memory model="dimm"><target><address base="`+value+`"></address></target></memory></devices></domain>`) != nil {
			t.Fatalf("usable base %q was marked", value)
		}
	}
	blank := memoryDevicesWithoutTargetAddress(`<domain><devices><memory model="nvdimm"><target><address base=""></address></target></memory></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "nvdimm" {
		t.Fatalf("blank base = %+v", blank)
	}
	spaces := memoryDevicesWithoutTargetAddress(`<domain><devices><memory model="virtio-mem"><target><address base="  "></address></target></memory></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "virtio-mem" {
		t.Fatalf("space-only base = %+v", spaces)
	}
	upper := memoryDevicesWithoutTargetAddress(`<domain><devices><memory model="dimm"><target><address base="0xABC"></address></target></memory></devices></domain>`)
	if len(upper) != 1 || upper[0].Model != "dimm" {
		t.Fatalf("uppercase base = %+v", upper)
	}
	bare := memoryDevicesWithoutTargetAddress(`<domain><devices><memory model="virtio-pmem"><target><address base="0x"></address></target></memory></devices></domain>`)
	if len(bare) != 1 || bare[0].Model != "virtio-pmem" {
		t.Fatalf("bare prefix = %+v", bare)
	}
	word := memoryDevicesWithoutTargetAddress(`<domain><devices><memory model="dimm"><target><address base="one"></address></target></memory></devices></domain>`)
	if len(word) != 1 || word[0].Model != "dimm" {
		t.Fatalf("word base = %+v", word)
	}
	padded := memoryDevicesWithoutTargetAddress(`<domain><devices><memory model="dimm"><target><address base=" 0x10 "></address></target></memory></devices></domain>`)
	if len(padded) != 1 || padded[0].Model != "dimm" {
		t.Fatalf("padded base = %+v", padded)
	}
	mixed := memoryDevicesWithoutTargetAddress(`<domain><devices><memory model="dimm"><target><address base="0x100"></address></target></memory><memory model="nvdimm"><target><address base=""></address></target></memory><memory model="virtio-pmem"><target><address></address></target></memory></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "nvdimm" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if memoryDevicesWithoutTargetAddress(`<domain><devices><memory model="dimm"><address type="dimm" base=""></address></memory></devices></domain>`) != nil {
		t.Fatal("device address was treated as the target address")
	}
	if memoryDevicesWithoutTargetAddress(`<domain><devices><memory model="dimm"><target><node><address base=""></address></node></target></memory></devices></domain>`) != nil {
		t.Fatal("nested base was treated as the target address")
	}
	if memoryDevicesWithoutTargetAddress(`<domain><devices><disk device="disk"><target><address base=""></address></target></disk></devices></domain>`) != nil {
		t.Fatal("disk was marked as a memory device")
	}
	if memoryDevicesWithoutTargetAddress(`<domain><memory unit="KiB"><target><address base=""></address></target></memory></domain>`) != nil {
		t.Fatal("guest memory was marked as a memory device")
	}
	if memoryDevicesWithoutTargetAddress("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if memoryDevicesWithoutTargetAddress("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingMemoryDeviceTargetAddress(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryDeviceTargetAddresses": []missingMemoryDeviceTargetAddress{{Model: "dimm"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicetargetaddress", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存设备目标地址", "target address base", "不改内存", "不显示基址", "data-tip", "没有写明内存设备地址", "dimm", "未写型号", "小写十六进制"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"0x10000000", "secret-base"} {
		if strings.Contains(body, secret) {
			t.Fatalf("notice leaked %s", secret)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydevicetargetaddress", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些内存设备已填写 target address base") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存设备目标地址已写成可选 0x 加小写十六进制，没有填写 base，没有内存设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
