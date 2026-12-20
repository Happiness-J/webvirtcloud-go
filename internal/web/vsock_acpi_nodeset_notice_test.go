package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVSocksWithoutACPINodeSet(t *testing.T) {
	if vsocksWithoutACPINodeSet(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a vsock was marked")
	}
	if vsocksWithoutACPINodeSet(`<domain><devices><vsock model="virtio"><cid address="3"></cid></vsock></devices></domain>`) != nil {
		t.Fatal("omitted acpi was marked")
	}
	if vsocksWithoutACPINodeSet(`<domain><devices><vsock model="virtio"><acpi index="0"></acpi></vsock></devices></domain>`) != nil {
		t.Fatal("omitted nodeset was marked")
	}
	for _, value := range []string{"0", "1-3", "0-1,^2", "0,2,4", " 0-1, ^3 "} {
		if vsocksWithoutACPINodeSet(`<domain><devices><vsock model="virtio"><acpi nodeset="`+value+`"></acpi></vsock></devices></domain>`) != nil {
			t.Fatalf("usable acpi nodeset %q was marked", value)
		}
	}
	blank := vsocksWithoutACPINodeSet(`<domain><devices><vsock model="virtio"><acpi nodeset=""></acpi></vsock></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "" {
		t.Fatalf("blank nodeset = %+v", blank)
	}
	spaces := vsocksWithoutACPINodeSet(`<domain><devices><vsock model="virtio"><acpi nodeset="  "></acpi></vsock></devices></domain>`)
	if len(spaces) != 1 {
		t.Fatalf("space-only nodeset = %+v", spaces)
	}
	for _, value := range []string{"bad", "0-", "-1", "0--1", "^", "0-1,node", "1.5"} {
		got := vsocksWithoutACPINodeSet(`<domain><devices><vsock model="virtio"><acpi nodeset="` + value + `"></acpi></vsock></devices></domain>`)
		if len(got) != 1 {
			t.Fatalf("unusable nodeset %q = %+v", value, got)
		}
		if strings.Contains(got[0].Label, value) {
			t.Fatalf("label leaked nodeset %q", value)
		}
	}
	mixed := vsocksWithoutACPINodeSet(`<domain><devices><vsock model="virtio"><acpi index="0" nodeset="0-1"></acpi></vsock><vsock model="virtio"><acpi nodeset=""></acpi></vsock><vsock model="virtio"></vsock></devices></domain>`)
	if len(mixed) != 1 {
		t.Fatalf("mixed = %+v", mixed)
	}
	if vsocksWithoutACPINodeSet(`<domain><devices><vsock model="other"><cid address="3"></cid></vsock></devices></domain>`) != nil {
		t.Fatal("model was treated as an acpi nodeset")
	}
	if vsocksWithoutACPINodeSet(`<domain><devices><vsock model="virtio"><acpi index="bad"></acpi></vsock></devices></domain>`) != nil {
		t.Fatal("acpi index was treated as a nodeset")
	}
	if vsocksWithoutACPINodeSet(`<domain><devices><vsock model="virtio"><cid><acpi nodeset=""></acpi></cid></vsock></devices></domain>`) != nil {
		t.Fatal("nested nodeset was treated as the device nodeset")
	}
	if vsocksWithoutACPINodeSet(`<domain><devices><channel type="unix"><acpi nodeset=""></acpi><target type="virtio" name="org.qemu.guest_agent.0"/></channel></devices></domain>`) != nil {
		t.Fatal("channel was marked as a vsock")
	}
	if vsocksWithoutACPINodeSet(`<domain><vsock model="virtio"><acpi nodeset=""></acpi></vsock></domain>`) != nil {
		t.Fatal("vsock outside devices was marked")
	}
	if vsocksWithoutACPINodeSet("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if vsocksWithoutACPINodeSet("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingVsockACPINodeSet(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVsockACPINodeSets": []missingVsockACPINodeSet{{}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvsockacpinodeset", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明客户机套接字 ACPI 节点集", "acpi nodeset", "不改设备", "不显示节点集", "data-tip", "没有写明客户机套接字 ACPI 序号", "未写可用 ACPI 节点集"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "nodeset=\"") || strings.Contains(body, "bad") {
		t.Fatal("rendered notice showed a nodeset")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvsockacpinodeset", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些客户机套接字已填写 acpi nodeset") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "客户机套接字 ACPI 节点集已是 CPU 集合，没有填写 nodeset，没有 vsock，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
