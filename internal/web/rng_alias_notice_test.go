package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRNGsWithoutAlias(t *testing.T) {
	if rngsWithoutAlias(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an RNG device was marked")
	}
	if rngsWithoutAlias(`<domain><devices><rng model="virtio"><backend model="random"/></rng></devices></domain>`) != nil {
		t.Fatal("omitted alias was marked")
	}
	for _, value := range []string{"rng0", "ua-rng", "rng.0", "rng_1"} {
		if rngsWithoutAlias(`<domain><devices><rng model="virtio"><alias name="`+value+`"></alias></rng></devices></domain>`) != nil {
			t.Fatalf("usable alias %q was marked", value)
		}
	}
	blank := rngsWithoutAlias(`<domain><devices><rng model="virtio"><alias name=""></alias></rng></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio" {
		t.Fatalf("blank alias = %+v", blank)
	}
	missingName := rngsWithoutAlias(`<domain><devices><rng model="virtio-transitional"><alias></alias></rng></devices></domain>`)
	if len(missingName) != 1 || missingName[0].Model != "virtio-transitional" {
		t.Fatalf("missing alias name = %+v", missingName)
	}
	padded := rngsWithoutAlias(`<domain><devices><rng model="virtio"><alias name=" rng0 "></alias></rng></devices></domain>`)
	if len(padded) != 1 || padded[0].Model != "virtio" {
		t.Fatalf("padded alias = %+v", padded)
	}
	spaced := rngsWithoutAlias(`<domain><devices><rng model="virtio"><alias name="rng 0"></alias></rng></devices></domain>`)
	if len(spaced) != 1 || spaced[0].Model != "virtio" {
		t.Fatalf("spaced alias = %+v", spaced)
	}
	slash := rngsWithoutAlias(`<domain><devices><rng model="virtio"><alias name="rng/0"></alias></rng></devices></domain>`)
	if len(slash) != 1 || slash[0].Model != "virtio" {
		t.Fatalf("slash alias = %+v", slash)
	}
	unnamed := rngsWithoutAlias(`<domain><devices><rng><alias name=""></alias></rng></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed rng = %+v", unnamed)
	}
	mixed := rngsWithoutAlias(`<domain><devices><rng model="virtio"><alias name="rng0"></alias></rng><rng model="virtio-non-transitional"><alias name=""></alias></rng><rng model="virtio"></rng></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "virtio-non-transitional" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if rngsWithoutAlias(`<domain><devices><rng model="virtio"><driver packed="on"></driver></rng></devices></domain>`) != nil {
		t.Fatal("model or driver was treated as an alias")
	}
	if rngsWithoutAlias(`<domain><devices><rng model="virtio"><backend model="random"><alias name=""></alias></backend></rng></devices></domain>`) != nil {
		t.Fatal("nested alias was treated as the rng alias")
	}
	if rngsWithoutAlias(`<domain><devices><crypto model="virtio"><alias name=""></alias></crypto></devices></domain>`) != nil {
		t.Fatal("crypto was marked as an rng")
	}
	if rngsWithoutAlias(`<domain><rng model="virtio"><alias name=""></alias></rng></domain>`) != nil {
		t.Fatal("rng outside devices was marked")
	}
	if rngsWithoutAlias("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if rngsWithoutAlias("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingRNGAlias(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRNGAliases": []missingRNGAlias{{Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingrngalias", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明随机数设备别名", "alias", "不改设备", "data-tip", "没有写明随机数设备型号", "virtio", "未写型号", "不显示别名"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"ua-secret", "rng/0", "name=\""} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered an alias via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingrngalias", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些随机数设备已填写 alias") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "随机数设备别名已由字母、数字、下划线、连字符或点组成，没有填写 alias，没有随机数设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
