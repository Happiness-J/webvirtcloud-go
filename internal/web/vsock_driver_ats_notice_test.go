package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVSocksWithoutDriverATS(t *testing.T) {
	if vsocksWithoutDriverATS(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a vsock was marked")
	}
	if vsocksWithoutDriverATS(`<domain><devices><vsock model="virtio"><cid address="3"></cid></vsock></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	if vsocksWithoutDriverATS(`<domain><devices><vsock model="virtio"><driver name="vhost"></driver></vsock></devices></domain>`) != nil {
		t.Fatal("omitted ats was marked")
	}
	if vsocksWithoutDriverATS(`<domain><devices><vsock model="virtio"><driver iommu="maybe"></driver></vsock></devices></domain>`) != nil {
		t.Fatal("driver iommu was treated as address translation")
	}
	for _, value := range []string{"on", "off", "ON", "Off", " on ", " off "} {
		if vsocksWithoutDriverATS(`<domain><devices><vsock model="virtio"><driver ats="`+value+`"></driver></vsock></devices></domain>`) != nil {
			t.Fatalf("usable driver ats %q was marked", value)
		}
	}
	blank := vsocksWithoutDriverATS(`<domain><devices><vsock model="virtio"><driver ats=""></driver></vsock></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "" {
		t.Fatalf("blank ats = %+v", blank)
	}
	spaces := vsocksWithoutDriverATS(`<domain><devices><vsock model="virtio"><driver ats="  "></driver></vsock></devices></domain>`)
	if len(spaces) != 1 {
		t.Fatalf("space-only ats = %+v", spaces)
	}
	for _, value := range []string{"maybe", "yes", "true", "1", "enabled"} {
		got := vsocksWithoutDriverATS(`<domain><devices><vsock model="virtio"><driver ats="` + value + `"></driver></vsock></devices></domain>`)
		if len(got) != 1 {
			t.Fatalf("unusable ats %q = %+v", value, got)
		}
		if strings.Contains(got[0].Label, value) {
			t.Fatalf("label leaked ats %q", value)
		}
	}
	mixed := vsocksWithoutDriverATS(`<domain><devices><vsock model="virtio"><driver ats="on"></driver></vsock><vsock model="virtio"><driver ats=""></driver></vsock><vsock model="virtio"></vsock></devices></domain>`)
	if len(mixed) != 1 {
		t.Fatalf("mixed = %+v", mixed)
	}
	if vsocksWithoutDriverATS(`<domain><devices><vsock model="other"><cid address="3"></cid></vsock></devices></domain>`) != nil {
		t.Fatal("model was treated as driver ats")
	}
	if vsocksWithoutDriverATS(`<domain><devices><vsock model="virtio"><cid><driver ats=""></driver></cid></vsock></devices></domain>`) != nil {
		t.Fatal("nested ats was treated as the device ats")
	}
	if vsocksWithoutDriverATS(`<domain><devices><channel type="unix"><driver ats=""></driver><target type="virtio" name="org.qemu.guest_agent.0"/></channel></devices></domain>`) != nil {
		t.Fatal("channel was marked as a vsock")
	}
	if vsocksWithoutDriverATS(`<domain><vsock model="virtio"><driver ats=""></driver></vsock></domain>`) != nil {
		t.Fatal("vsock outside devices was marked")
	}
	if vsocksWithoutDriverATS("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if vsocksWithoutDriverATS("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingVsockDriverATS(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVsockDriverATSs": []missingVsockDriverATS{{}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvsockdriverats", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明客户机套接字驱动地址转换", "driver ats", "不改设备", "data-tip", "没有写明客户机套接字驱动 IOMMU", "未写可用地址转换"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "ats=\"") || strings.Contains(body, "maybe") {
		t.Fatal("rendered notice showed an ats value")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvsockdriverats", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些客户机套接字已填写 driver ats") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "客户机套接字驱动地址转换已写成 on 或 off，没有填写 ats，没有 vsock，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
