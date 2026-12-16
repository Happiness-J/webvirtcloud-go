package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVSocksWithoutDriverPacked(t *testing.T) {
	if vsocksWithoutDriverPacked(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a vsock was marked")
	}
	if vsocksWithoutDriverPacked(`<domain><devices><vsock model="virtio"><cid address="3"></cid></vsock></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	if vsocksWithoutDriverPacked(`<domain><devices><vsock model="virtio"><driver name="vhost"></driver></vsock></devices></domain>`) != nil {
		t.Fatal("omitted packed was marked")
	}
	if vsocksWithoutDriverPacked(`<domain><devices><vsock model="virtio"><driver ats="maybe"></driver></vsock></devices></domain>`) != nil {
		t.Fatal("driver ats was treated as packed")
	}
	if vsocksWithoutDriverPacked(`<domain><devices><vsock model="virtio"><driver iommu="maybe"></driver></vsock></devices></domain>`) != nil {
		t.Fatal("driver iommu was treated as packed")
	}
	for _, value := range []string{"on", "off", "ON", "Off", " on ", " off "} {
		if vsocksWithoutDriverPacked(`<domain><devices><vsock model="virtio"><driver packed="`+value+`"></driver></vsock></devices></domain>`) != nil {
			t.Fatalf("usable driver packed %q was marked", value)
		}
	}
	blank := vsocksWithoutDriverPacked(`<domain><devices><vsock model="virtio"><driver packed=""></driver></vsock></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "" {
		t.Fatalf("blank packed = %+v", blank)
	}
	spaces := vsocksWithoutDriverPacked(`<domain><devices><vsock model="virtio"><driver packed="  "></driver></vsock></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Label != "" {
		t.Fatalf("space-only packed = %+v", spaces)
	}
	for _, value := range []string{"maybe", "yes", "true", "1", "enabled"} {
		got := vsocksWithoutDriverPacked(`<domain><devices><vsock model="virtio"><driver packed="` + value + `"></driver></vsock></devices></domain>`)
		if len(got) != 1 || got[0].Label != "" {
			t.Fatalf("unusable packed %q = %+v", value, got)
		}
	}
	mixed := vsocksWithoutDriverPacked(`<domain><devices><vsock model="virtio"><driver packed="on"></driver></vsock><vsock model="virtio"><driver packed=""></driver></vsock><vsock model="virtio"><driver></driver></vsock></devices></domain>`)
	if len(mixed) != 1 {
		t.Fatalf("mixed = %+v", mixed)
	}
	if vsocksWithoutDriverPacked(`<domain><devices><vsock model="virtio"><cid><driver packed=""></driver></cid></vsock></devices></domain>`) != nil {
		t.Fatal("nested packed was treated as the device packed")
	}
	if vsocksWithoutDriverPacked(`<domain><devices><rng model="virtio"><driver packed=""></driver></rng></devices></domain>`) != nil {
		t.Fatal("rng was marked as a vsock")
	}
	if vsocksWithoutDriverPacked(`<domain><vsock model="virtio"><driver packed=""></driver></vsock></domain>`) != nil {
		t.Fatal("vsock outside devices was marked")
	}
	if vsocksWithoutDriverPacked("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if vsocksWithoutDriverPacked("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingVsockDriverPacked(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVsockDriverPackeds": []missingVsockDriverPacked{{}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvsockdriverpacked", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明客户机套接字驱动打包", "driver packed", "不改设备", "data-tip", "没有写明客户机套接字驱动地址转换", "未写可用驱动打包"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "packed=\"") || strings.Contains(body, "maybe") {
		t.Fatal("rendered notice showed a packed value")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvsockdriverpacked", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些客户机套接字已填写 driver packed") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "客户机套接字驱动打包已写成 on 或 off，没有填写 packed，没有 vsock，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
