package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRNGsWithoutDriverIOMMU(t *testing.T) {
	if rngsWithoutDriverIOMMU(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an rng was marked")
	}
	if rngsWithoutDriverIOMMU(`<domain><devices><rng model="virtio"><backend model="random"/></rng></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	if rngsWithoutDriverIOMMU(`<domain><devices><rng model="virtio"><driver></driver></rng></devices></domain>`) != nil {
		t.Fatal("omitted iommu was marked")
	}
	for _, value := range []string{"on", "off", "ON", "Off", " on ", " off "} {
		if rngsWithoutDriverIOMMU(`<domain><devices><rng model="virtio"><driver iommu="`+value+`"></driver></rng></devices></domain>`) != nil {
			t.Fatalf("usable driver iommu %q was marked", value)
		}
	}
	blank := rngsWithoutDriverIOMMU(`<domain><devices><rng model="virtio"><driver iommu=""></driver></rng></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio" {
		t.Fatalf("blank iommu = %+v", blank)
	}
	spaces := rngsWithoutDriverIOMMU(`<domain><devices><rng model="virtio-transitional"><driver iommu="  "></driver></rng></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "virtio-transitional" {
		t.Fatalf("space-only iommu = %+v", spaces)
	}
	for _, value := range []string{"maybe", "yes", "true", "1", "enabled"} {
		got := rngsWithoutDriverIOMMU(`<domain><devices><rng model="virtio"><driver iommu="` + value + `"></driver></rng></devices></domain>`)
		if len(got) != 1 || got[0].Model != "virtio" {
			t.Fatalf("unusable iommu %q = %+v", value, got)
		}
	}
	unnamed := rngsWithoutDriverIOMMU(`<domain><devices><rng><driver iommu=""></driver></rng></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed rng = %+v", unnamed)
	}
	mixed := rngsWithoutDriverIOMMU(`<domain><devices><rng model="virtio"><driver iommu="on"></driver></rng><rng model="other"><driver iommu=""></driver></rng><rng model="virtio"></rng></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "other" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if rngsWithoutDriverIOMMU(`<domain><devices><rng model="virtio"><backend model="random"/></rng></devices></domain>`) != nil {
		t.Fatal("backend was treated as driver iommu")
	}
	if rngsWithoutDriverIOMMU(`<domain><devices><rng model="other"><driver packed="maybe"></driver></rng></devices></domain>`) != nil {
		t.Fatal("model or packed was treated as iommu")
	}
	if rngsWithoutDriverIOMMU(`<domain><devices><rng model="virtio"><backend><driver iommu=""></driver></backend></rng></devices></domain>`) != nil {
		t.Fatal("nested iommu was treated as the device iommu")
	}
	if rngsWithoutDriverIOMMU(`<domain><devices><crypto model="virtio"><driver iommu=""></driver></crypto></devices></domain>`) != nil {
		t.Fatal("crypto was marked as an rng")
	}
	if rngsWithoutDriverIOMMU(`<domain><rng model="virtio"><driver iommu=""></driver></rng></domain>`) != nil {
		t.Fatal("rng outside devices was marked")
	}
	if rngsWithoutDriverIOMMU("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if rngsWithoutDriverIOMMU("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingRNGDriverIOMMU(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRNGDriverIOMMUs": []missingRNGDriverIOMMU{{Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingrngdriveriommu", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明随机数设备驱动 IOMMU", "driver iommu", "不改设备", "data-tip", "没有写明随机数设备型号", "virtio", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "iommu=\"") || strings.Contains(body, "maybe") {
		t.Fatal("rendered notice showed an iommu value")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingrngdriveriommu", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些随机数设备已填写 driver iommu") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "随机数设备驱动 IOMMU 已写成 on 或 off，没有填写 iommu，没有随机数设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
