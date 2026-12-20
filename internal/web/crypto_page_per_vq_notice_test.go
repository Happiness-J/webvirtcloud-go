package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestCryptosWithoutPagePerVQ(t *testing.T) {
	if cryptosWithoutPagePerVQ(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a crypto device was marked")
	}
	if cryptosWithoutPagePerVQ(`<domain><devices><crypto model="virtio"></crypto></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	if cryptosWithoutPagePerVQ(`<domain><devices><crypto model="virtio"><driver></driver></crypto></devices></domain>`) != nil {
		t.Fatal("omitted page_per_vq was marked")
	}
	for _, value := range []string{"on", "off", "ON", "Off", " on ", " off "} {
		if cryptosWithoutPagePerVQ(`<domain><devices><crypto model="virtio"><driver page_per_vq="`+value+`"></driver></crypto></devices></domain>`) != nil {
			t.Fatalf("usable page_per_vq %q was marked", value)
		}
	}
	blank := cryptosWithoutPagePerVQ(`<domain><devices><crypto model="virtio"><driver page_per_vq=""></driver></crypto></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio" {
		t.Fatalf("blank page_per_vq = %+v", blank)
	}
	spaces := cryptosWithoutPagePerVQ(`<domain><devices><crypto model="virtio"><driver page_per_vq="  "></driver></crypto></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "virtio" {
		t.Fatalf("space-only page_per_vq = %+v", spaces)
	}
	for _, value := range []string{"maybe", "yes", "true", "1", "enabled"} {
		got := cryptosWithoutPagePerVQ(`<domain><devices><crypto model="virtio"><driver page_per_vq="` + value + `"></driver></crypto></devices></domain>`)
		if len(got) != 1 || got[0].Model != "virtio" {
			t.Fatalf("unusable page_per_vq %q = %+v", value, got)
		}
	}
	mixed := cryptosWithoutPagePerVQ(`<domain><devices><crypto model="virtio"><driver page_per_vq="on"></driver></crypto><crypto model="other"><driver page_per_vq=""></driver></crypto><crypto model="virtio"><driver></driver></crypto></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "other" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if cryptosWithoutPagePerVQ(`<domain><devices><crypto model="other"><driver packed="maybe"></driver></crypto></devices></domain>`) != nil {
		t.Fatal("model or packed was treated as page_per_vq")
	}
	if cryptosWithoutPagePerVQ(`<domain><devices><crypto model="other"><driver iommu="maybe"></driver></crypto></devices></domain>`) != nil {
		t.Fatal("driver iommu was treated as page_per_vq")
	}
	if cryptosWithoutPagePerVQ(`<domain><devices><crypto model="virtio"><backend><driver page_per_vq=""></driver></backend></crypto></devices></domain>`) != nil {
		t.Fatal("nested page_per_vq was treated as the device page_per_vq")
	}
	if cryptosWithoutPagePerVQ(`<domain><devices><rng model="virtio"><driver page_per_vq=""></driver></rng></devices></domain>`) != nil {
		t.Fatal("rng was marked as a crypto device")
	}
	if cryptosWithoutPagePerVQ(`<domain><crypto model="virtio"><driver page_per_vq=""></driver></crypto></domain>`) != nil {
		t.Fatal("crypto outside devices was marked")
	}
	unnamed := cryptosWithoutPagePerVQ(`<domain><devices><crypto><driver page_per_vq=""></driver></crypto></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed crypto = %+v", unnamed)
	}
	if cryptosWithoutPagePerVQ("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if cryptosWithoutPagePerVQ("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingCryptoPagePerVQ(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingCryptoPagePerVQs": []missingCryptoPagePerVQ{{Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcryptopagepervq", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明加密设备按队列分页", "driver page_per_vq", "不改设备", "data-tip", "没有写明加密设备驱动 IOMMU", "virtio", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "page_per_vq=\"") || strings.Contains(body, "maybe") {
		t.Fatal("rendered notice showed a page_per_vq value")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcryptopagepervq", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些加密设备已填写 driver page_per_vq") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "加密设备按队列分页已写成 on 或 off，没有填写 page_per_vq，没有加密设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
