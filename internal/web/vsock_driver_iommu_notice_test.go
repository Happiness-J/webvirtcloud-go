package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVSocksWithoutDriverIOMMU(t *testing.T) {
	if vsocksWithoutDriverIOMMU(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a vsock was marked")
	}
	if vsocksWithoutDriverIOMMU(`<domain><devices><vsock model="virtio"><cid address="3"></cid></vsock></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	if vsocksWithoutDriverIOMMU(`<domain><devices><vsock model="virtio"><driver name="vhost"></driver></vsock></devices></domain>`) != nil {
		t.Fatal("omitted iommu was marked")
	}
	for _, value := range []string{"on", "off", "ON", "Off", " on ", " off "} {
		if vsocksWithoutDriverIOMMU(`<domain><devices><vsock model="virtio"><driver iommu="`+value+`"></driver></vsock></devices></domain>`) != nil {
			t.Fatalf("usable driver iommu %q was marked", value)
		}
	}
	blank := vsocksWithoutDriverIOMMU(`<domain><devices><vsock model="virtio"><driver iommu=""></driver></vsock></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "" {
		t.Fatalf("blank iommu = %+v", blank)
	}
	spaces := vsocksWithoutDriverIOMMU(`<domain><devices><vsock model="virtio"><driver iommu="  "></driver></vsock></devices></domain>`)
	if len(spaces) != 1 {
		t.Fatalf("space-only iommu = %+v", spaces)
	}
	for _, value := range []string{"maybe", "yes", "true", "1", "enabled"} {
		got := vsocksWithoutDriverIOMMU(`<domain><devices><vsock model="virtio"><driver iommu="` + value + `"></driver></vsock></devices></domain>`)
		if len(got) != 1 {
			t.Fatalf("unusable iommu %q = %+v", value, got)
		}
		if strings.Contains(got[0].Label, value) {
			t.Fatalf("label leaked iommu %q", value)
		}
	}
	mixed := vsocksWithoutDriverIOMMU(`<domain><devices><vsock model="virtio"><driver iommu="on"></driver></vsock><vsock model="virtio"><driver iommu=""></driver></vsock><vsock model="virtio"></vsock></devices></domain>`)
	if len(mixed) != 1 {
		t.Fatalf("mixed = %+v", mixed)
	}
	if vsocksWithoutDriverIOMMU(`<domain><devices><vsock model="other"><cid address="3"></cid></vsock></devices></domain>`) != nil {
		t.Fatal("model was treated as driver iommu")
	}
	if vsocksWithoutDriverIOMMU(`<domain><devices><vsock model="virtio"><cid><driver iommu=""></driver></cid></vsock></devices></domain>`) != nil {
		t.Fatal("nested iommu was treated as the device iommu")
	}
	if vsocksWithoutDriverIOMMU(`<domain><devices><channel type="unix"><driver iommu=""></driver><target type="virtio" name="org.qemu.guest_agent.0"/></channel></devices></domain>`) != nil {
		t.Fatal("channel was marked as a vsock")
	}
	if vsocksWithoutDriverIOMMU(`<domain><vsock model="virtio"><driver iommu=""></driver></vsock></domain>`) != nil {
		t.Fatal("vsock outside devices was marked")
	}
	if vsocksWithoutDriverIOMMU("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if vsocksWithoutDriverIOMMU("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingVsockDriverIOMMU(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVsockDriverIOMMUs": []missingVsockDriverIOMMU{{}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvsockdriveriommu", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明客户机套接字驱动 IOMMU", "driver iommu", "不改设备", "data-tip", "没有写明客户机套接字型号", "未写可用驱动 IOMMU"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "iommu=\"") || strings.Contains(body, "maybe") {
		t.Fatal("rendered notice showed an iommu value")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvsockdriveriommu", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些客户机套接字已填写 driver iommu") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "客户机套接字驱动 IOMMU 已写成 on 或 off，没有填写 iommu，没有 vsock，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
