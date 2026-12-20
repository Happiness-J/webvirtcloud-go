package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestCryptosWithoutDriverPacked(t *testing.T) {
	if cryptosWithoutDriverPacked(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a crypto device was marked")
	}
	if cryptosWithoutDriverPacked(`<domain><devices><crypto model="virtio"></crypto></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	if cryptosWithoutDriverPacked(`<domain><devices><crypto model="virtio"><driver></driver></crypto></devices></domain>`) != nil {
		t.Fatal("omitted packed was marked")
	}
	for _, value := range []string{"on", "off", "ON", "Off", " on ", " off "} {
		if cryptosWithoutDriverPacked(`<domain><devices><crypto model="virtio"><driver packed="`+value+`"></driver></crypto></devices></domain>`) != nil {
			t.Fatalf("usable packed %q was marked", value)
		}
	}
	blank := cryptosWithoutDriverPacked(`<domain><devices><crypto model="virtio"><driver packed=""></driver></crypto></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio" {
		t.Fatalf("blank packed = %+v", blank)
	}
	spaces := cryptosWithoutDriverPacked(`<domain><devices><crypto model="virtio"><driver packed="  "></driver></crypto></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "virtio" {
		t.Fatalf("space-only packed = %+v", spaces)
	}
	for _, value := range []string{"maybe", "yes", "true", "1", "enabled"} {
		got := cryptosWithoutDriverPacked(`<domain><devices><crypto model="virtio"><driver packed="` + value + `"></driver></crypto></devices></domain>`)
		if len(got) != 1 || got[0].Model != "virtio" {
			t.Fatalf("unusable packed %q = %+v", value, got)
		}
	}
	mixed := cryptosWithoutDriverPacked(`<domain><devices><crypto model="virtio"><driver packed="on"></driver></crypto><crypto model="other"><driver packed=""></driver></crypto><crypto model="virtio"><driver></driver></crypto></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "other" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if cryptosWithoutDriverPacked(`<domain><devices><crypto model="other"><driver ats="maybe"></driver></crypto></devices></domain>`) != nil {
		t.Fatal("model or ats was treated as packed")
	}
	if cryptosWithoutDriverPacked(`<domain><devices><crypto model="other"><driver iommu="maybe"></driver></crypto></devices></domain>`) != nil {
		t.Fatal("driver iommu was treated as packed")
	}
	if cryptosWithoutDriverPacked(`<domain><devices><crypto model="virtio"><backend><driver packed=""></driver></backend></crypto></devices></domain>`) != nil {
		t.Fatal("nested packed was treated as the device packed")
	}
	if cryptosWithoutDriverPacked(`<domain><devices><rng model="virtio"><driver packed=""></driver></rng></devices></domain>`) != nil {
		t.Fatal("rng was marked as a crypto device")
	}
	if cryptosWithoutDriverPacked(`<domain><crypto model="virtio"><driver packed=""></driver></crypto></domain>`) != nil {
		t.Fatal("crypto outside devices was marked")
	}
	unnamed := cryptosWithoutDriverPacked(`<domain><devices><crypto><driver packed=""></driver></crypto></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed crypto = %+v", unnamed)
	}
	if cryptosWithoutDriverPacked("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if cryptosWithoutDriverPacked("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingCryptoDriverPacked(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingCryptoDriverPackeds": []missingCryptoDriverPacked{{Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcryptodriverpacked", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明加密设备驱动打包", "driver packed", "不改设备", "data-tip", "没有写明加密设备驱动 IOMMU", "virtio", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "packed=\"") || strings.Contains(body, "maybe") {
		t.Fatal("rendered notice showed a packed value")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcryptodriverpacked", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些加密设备已填写 driver packed") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "加密设备驱动打包已写成 on 或 off，没有填写 packed，没有加密设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
