package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVSocksWithoutPagePerVQ(t *testing.T) {
	if vsocksWithoutPagePerVQ(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a vsock was marked")
	}
	if vsocksWithoutPagePerVQ(`<domain><devices><vsock model="virtio"><cid address="3"></cid></vsock></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	if vsocksWithoutPagePerVQ(`<domain><devices><vsock model="virtio"><driver name="vhost"></driver></vsock></devices></domain>`) != nil {
		t.Fatal("omitted page_per_vq was marked")
	}
	if vsocksWithoutPagePerVQ(`<domain><devices><vsock model="virtio"><driver ats="maybe"></driver></vsock></devices></domain>`) != nil {
		t.Fatal("driver ats was treated as page_per_vq")
	}
	if vsocksWithoutPagePerVQ(`<domain><devices><vsock model="virtio"><driver packed="maybe"></driver></vsock></devices></domain>`) != nil {
		t.Fatal("driver packed was treated as page_per_vq")
	}
	for _, value := range []string{"on", "off", "ON", "Off", " on ", " off "} {
		if vsocksWithoutPagePerVQ(`<domain><devices><vsock model="virtio"><driver page_per_vq="`+value+`"></driver></vsock></devices></domain>`) != nil {
			t.Fatalf("usable driver page_per_vq %q was marked", value)
		}
	}
	blank := vsocksWithoutPagePerVQ(`<domain><devices><vsock model="virtio"><driver page_per_vq=""></driver></vsock></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "" {
		t.Fatalf("blank page_per_vq = %+v", blank)
	}
	spaces := vsocksWithoutPagePerVQ(`<domain><devices><vsock model="virtio"><driver page_per_vq="  "></driver></vsock></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Label != "" {
		t.Fatalf("space-only page_per_vq = %+v", spaces)
	}
	for _, value := range []string{"maybe", "yes", "true", "1", "enabled"} {
		got := vsocksWithoutPagePerVQ(`<domain><devices><vsock model="virtio"><driver page_per_vq="` + value + `"></driver></vsock></devices></domain>`)
		if len(got) != 1 || got[0].Label != "" {
			t.Fatalf("unusable page_per_vq %q = %+v", value, got)
		}
	}
	mixed := vsocksWithoutPagePerVQ(`<domain><devices><vsock model="virtio"><driver page_per_vq="on"></driver></vsock><vsock model="virtio"><driver page_per_vq=""></driver></vsock><vsock model="virtio"><driver></driver></vsock></devices></domain>`)
	if len(mixed) != 1 {
		t.Fatalf("mixed = %+v", mixed)
	}
	if vsocksWithoutPagePerVQ(`<domain><devices><vsock model="virtio"><cid><driver page_per_vq=""></driver></cid></vsock></devices></domain>`) != nil {
		t.Fatal("nested page_per_vq was treated as the device page_per_vq")
	}
	if vsocksWithoutPagePerVQ(`<domain><devices><rng model="virtio"><driver page_per_vq=""></driver></rng></devices></domain>`) != nil {
		t.Fatal("rng was marked as a vsock")
	}
	if vsocksWithoutPagePerVQ(`<domain><vsock model="virtio"><driver page_per_vq=""></driver></vsock></domain>`) != nil {
		t.Fatal("vsock outside devices was marked")
	}
	if vsocksWithoutPagePerVQ("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if vsocksWithoutPagePerVQ("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingVsockPagePerVQ(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVsockPagePerVQs": []missingVsockPagePerVQ{{}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvsockpagepervq", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明客户机套接字按队列分页", "driver page_per_vq", "不改设备", "data-tip", "没有写明客户机套接字驱动地址转换", "未写可用按队列分页"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "page_per_vq=\"") || strings.Contains(body, "maybe") {
		t.Fatal("rendered notice showed a page_per_vq value")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvsockpagepervq", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些客户机套接字已填写 driver page_per_vq") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "客户机套接字按队列分页已写成 on 或 off，没有填写 page_per_vq，没有 vsock，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
