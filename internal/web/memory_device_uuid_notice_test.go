package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMemoryDevicesWithoutUUID(t *testing.T) {
	valid := "123e4567-e89b-12d3-a456-426614174000"
	compact := "123e4567e89b12d3a456426614174000"
	if memoryDevicesWithoutUUID(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory device was marked")
	}
	if memoryDevicesWithoutUUID(`<domain><devices><memory model="dimm"><target><size unit="KiB">524288</size></target></memory></devices></domain>`) != nil {
		t.Fatal("omitted uuid was marked")
	}
	if memoryDevicesWithoutUUID(`<domain><devices><memory model="nvdimm"><uuid>`+valid+`</uuid></memory></devices></domain>`) != nil {
		t.Fatal("hyphenated uuid was marked")
	}
	if memoryDevicesWithoutUUID(`<domain><devices><memory model="virtio-mem"><uuid> `+compact+` </uuid></memory></devices></domain>`) != nil {
		t.Fatal("padded compact uuid was marked")
	}
	if memoryDevicesWithoutUUID(`<domain><devices><memory model="dimm"><uuid> `+strings.ToUpper(valid)+` </uuid></memory></devices></domain>`) != nil {
		t.Fatal("uppercase hyphenated uuid was marked")
	}
	blank := memoryDevicesWithoutUUID(`<domain><devices><memory model="nvdimm"><uuid></uuid></memory></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "nvdimm" {
		t.Fatalf("blank uuid = %+v", blank)
	}
	padded := memoryDevicesWithoutUUID(`<domain><devices><memory model="virtio-mem"><uuid>  </uuid></memory></devices></domain>`)
	if len(padded) != 1 || padded[0].Model != "virtio-mem" {
		t.Fatalf("padded uuid = %+v", padded)
	}
	shortID := memoryDevicesWithoutUUID(`<domain><devices><memory model="dimm"><uuid>123e4567-e89b-12d3-a456</uuid></memory></devices></domain>`)
	if len(shortID) != 1 || shortID[0].Model != "dimm" {
		t.Fatalf("short uuid = %+v", shortID)
	}
	unnamed := memoryDevicesWithoutUUID(`<domain><devices><memory><uuid>not-a-uuid</uuid></memory></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := memoryDevicesWithoutUUID(`<domain><devices><memory model="dimm"><uuid>` + valid + `</uuid></memory><memory model="virtio-pmem"><uuid></uuid></memory></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "virtio-pmem" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if memoryDevicesWithoutUUID(`<domain><uuid>`+valid+`</uuid><devices><memory model="dimm"><target><size unit="KiB">4</size></target></memory></devices></domain>`) != nil {
		t.Fatal("guest uuid was marked as a memory device identifier")
	}
	if memoryDevicesWithoutUUID(`<domain><devices><memory model="dimm" uuid=""><target><size unit="KiB">4</size></target></memory></devices></domain>`) != nil {
		t.Fatal("uuid attribute was marked")
	}
	if memoryDevicesWithoutUUID(`<domain><devices><memory model="dimm"><target><uuid></uuid></target></memory></devices></domain>`) != nil {
		t.Fatal("nested uuid was marked")
	}
	if memoryDevicesWithoutUUID(`<domain><devices><disk device="disk"><source><uuid></uuid></source></disk></devices></domain>`) != nil {
		t.Fatal("disk was marked as a memory device")
	}
	if memoryDevicesWithoutUUID(`<domain><memory><uuid></uuid></memory></domain>`) != nil {
		t.Fatal("guest memory was marked as a memory device")
	}
	if memoryDevicesWithoutUUID("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if memoryDevicesWithoutUUID("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingMemoryDeviceUUID(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryDeviceUUIDs": []missingMemoryDeviceUUID{{Model: "dimm"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydeviceuuid", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存设备标识", "uuid", "不改内存", "data-tip", "没有写明内存设备型号", "dimm", "未写型号", "不显示标识内容"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"123e4567", "not-a-uuid", "<uuid></uuid>"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered an identifier via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorydeviceuuid", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些内存设备已填写 uuid") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存设备标识已写成 UUID，没有填写 uuid，没有内存设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
