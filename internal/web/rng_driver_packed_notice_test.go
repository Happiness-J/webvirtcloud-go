package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRNGsWithoutDriverPacked(t *testing.T) {
	if rngsWithoutDriverPacked(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an rng was marked")
	}
	if rngsWithoutDriverPacked(`<domain><devices><rng model="virtio"><backend model="random"/></rng></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	if rngsWithoutDriverPacked(`<domain><devices><rng model="virtio"><driver></driver></rng></devices></domain>`) != nil {
		t.Fatal("omitted packed was marked")
	}
	for _, value := range []string{"on", "off", "ON", "Off", " on ", " off "} {
		if rngsWithoutDriverPacked(`<domain><devices><rng model="virtio"><driver packed="`+value+`"></driver></rng></devices></domain>`) != nil {
			t.Fatalf("usable driver packed %q was marked", value)
		}
	}
	blank := rngsWithoutDriverPacked(`<domain><devices><rng model="virtio"><driver packed=""></driver></rng></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio" {
		t.Fatalf("blank packed = %+v", blank)
	}
	spaces := rngsWithoutDriverPacked(`<domain><devices><rng model="virtio-transitional"><driver packed="  "></driver></rng></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "virtio-transitional" {
		t.Fatalf("space-only packed = %+v", spaces)
	}
	for _, value := range []string{"maybe", "yes", "true", "1", "enabled"} {
		got := rngsWithoutDriverPacked(`<domain><devices><rng model="virtio"><driver packed="` + value + `"></driver></rng></devices></domain>`)
		if len(got) != 1 || got[0].Model != "virtio" {
			t.Fatalf("unusable packed %q = %+v", value, got)
		}
	}
	unnamed := rngsWithoutDriverPacked(`<domain><devices><rng><driver packed=""></driver></rng></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed rng = %+v", unnamed)
	}
	mixed := rngsWithoutDriverPacked(`<domain><devices><rng model="virtio"><driver packed="on"></driver></rng><rng model="other"><driver packed=""></driver></rng><rng model="virtio"></rng></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "other" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if rngsWithoutDriverPacked(`<domain><devices><rng model="virtio"><backend model="random"/></rng></devices></domain>`) != nil {
		t.Fatal("backend was treated as driver packed")
	}
	if rngsWithoutDriverPacked(`<domain><devices><rng model="other"><driver iommu="maybe"></driver></rng></devices></domain>`) != nil {
		t.Fatal("model or iommu was treated as packed")
	}
	if rngsWithoutDriverPacked(`<domain><devices><rng model="virtio"><backend><driver packed=""></driver></backend></rng></devices></domain>`) != nil {
		t.Fatal("nested packed was treated as the device packed")
	}
	if rngsWithoutDriverPacked(`<domain><devices><crypto model="virtio"><driver packed=""></driver></crypto></devices></domain>`) != nil {
		t.Fatal("crypto was marked as an rng")
	}
	if rngsWithoutDriverPacked(`<domain><rng model="virtio"><driver packed=""></driver></rng></domain>`) != nil {
		t.Fatal("rng outside devices was marked")
	}
	if rngsWithoutDriverPacked("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if rngsWithoutDriverPacked("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingRNGDriverPacked(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRNGDriverPackeds": []missingRNGDriverPacked{{Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingrngdriverpacked", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明随机数设备驱动打包", "driver packed", "不改设备", "data-tip", "没有写明随机数设备驱动 IOMMU", "virtio", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "packed=\"") || strings.Contains(body, "maybe") {
		t.Fatal("rendered notice showed a packed value")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingrngdriverpacked", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些随机数设备已填写 driver packed") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "随机数设备驱动打包已写成 on 或 off，没有填写 packed，没有随机数设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
