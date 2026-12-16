package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRNGsWithoutPagePerVQ(t *testing.T) {
	if rngsWithoutPagePerVQ(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an rng was marked")
	}
	if rngsWithoutPagePerVQ(`<domain><devices><rng model="virtio"><backend model="random"/></rng></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	if rngsWithoutPagePerVQ(`<domain><devices><rng model="virtio"><driver></driver></rng></devices></domain>`) != nil {
		t.Fatal("omitted page_per_vq was marked")
	}
	for _, value := range []string{"on", "off", "ON", "Off", " on ", " off "} {
		if rngsWithoutPagePerVQ(`<domain><devices><rng model="virtio"><driver page_per_vq="`+value+`"></driver></rng></devices></domain>`) != nil {
			t.Fatalf("usable page_per_vq %q was marked", value)
		}
	}
	blank := rngsWithoutPagePerVQ(`<domain><devices><rng model="virtio"><driver page_per_vq=""></driver></rng></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio" {
		t.Fatalf("blank page_per_vq = %+v", blank)
	}
	spaces := rngsWithoutPagePerVQ(`<domain><devices><rng model="virtio-transitional"><driver page_per_vq="  "></driver></rng></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "virtio-transitional" {
		t.Fatalf("space-only page_per_vq = %+v", spaces)
	}
	for _, value := range []string{"maybe", "yes", "true", "1", "enabled"} {
		got := rngsWithoutPagePerVQ(`<domain><devices><rng model="virtio"><driver page_per_vq="` + value + `"></driver></rng></devices></domain>`)
		if len(got) != 1 || got[0].Model != "virtio" {
			t.Fatalf("unusable page_per_vq %q = %+v", value, got)
		}
	}
	unnamed := rngsWithoutPagePerVQ(`<domain><devices><rng><driver page_per_vq=""></driver></rng></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed rng = %+v", unnamed)
	}
	mixed := rngsWithoutPagePerVQ(`<domain><devices><rng model="virtio"><driver page_per_vq="on"></driver></rng><rng model="other"><driver page_per_vq=""></driver></rng><rng model="virtio"></rng></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "other" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if rngsWithoutPagePerVQ(`<domain><devices><rng model="virtio"><backend model="random"/></rng></devices></domain>`) != nil {
		t.Fatal("backend was treated as page_per_vq")
	}
	if rngsWithoutPagePerVQ(`<domain><devices><rng model="other"><driver iommu="maybe"></driver></rng></devices></domain>`) != nil {
		t.Fatal("model or iommu was treated as page_per_vq")
	}
	if rngsWithoutPagePerVQ(`<domain><devices><rng model="virtio"><backend><driver page_per_vq=""></driver></backend></rng></devices></domain>`) != nil {
		t.Fatal("nested page_per_vq was treated as the device page_per_vq")
	}
	if rngsWithoutPagePerVQ(`<domain><devices><crypto model="virtio"><driver page_per_vq=""></driver></crypto></devices></domain>`) != nil {
		t.Fatal("crypto was marked as an rng")
	}
	if rngsWithoutPagePerVQ(`<domain><rng model="virtio"><driver page_per_vq=""></driver></rng></domain>`) != nil {
		t.Fatal("rng outside devices was marked")
	}
	if rngsWithoutPagePerVQ("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if rngsWithoutPagePerVQ("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingRNGPagePerVQ(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRNGPagePerVQs": []missingRNGPagePerVQ{{Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingrngpagepervq", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明随机数设备按队列分页", "driver page_per_vq", "不改设备", "data-tip", "没有写明随机数设备驱动 IOMMU", "virtio", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "page_per_vq=\"") || strings.Contains(body, "maybe") {
		t.Fatal("rendered notice showed a page_per_vq value")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingrngpagepervq", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些随机数设备已填写 driver page_per_vq") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "随机数设备按队列分页已写成 on 或 off，没有填写 page_per_vq，没有随机数设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
