package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRNGsWithoutDriverATS(t *testing.T) {
	if rngsWithoutDriverATS(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an rng was marked")
	}
	if rngsWithoutDriverATS(`<domain><devices><rng model="virtio"><backend model="random"/></rng></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	if rngsWithoutDriverATS(`<domain><devices><rng model="virtio"><driver></driver></rng></devices></domain>`) != nil {
		t.Fatal("omitted ats was marked")
	}
	for _, value := range []string{"on", "off", "ON", "Off", " on ", " off "} {
		if rngsWithoutDriverATS(`<domain><devices><rng model="virtio"><driver ats="`+value+`"></driver></rng></devices></domain>`) != nil {
			t.Fatalf("usable driver ats %q was marked", value)
		}
	}
	blank := rngsWithoutDriverATS(`<domain><devices><rng model="virtio"><driver ats=""></driver></rng></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio" {
		t.Fatalf("blank ats = %+v", blank)
	}
	spaces := rngsWithoutDriverATS(`<domain><devices><rng model="virtio-transitional"><driver ats="  "></driver></rng></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "virtio-transitional" {
		t.Fatalf("space-only ats = %+v", spaces)
	}
	for _, value := range []string{"maybe", "yes", "true", "1", "enabled"} {
		got := rngsWithoutDriverATS(`<domain><devices><rng model="virtio"><driver ats="` + value + `"></driver></rng></devices></domain>`)
		if len(got) != 1 || got[0].Model != "virtio" {
			t.Fatalf("unusable ats %q = %+v", value, got)
		}
	}
	unnamed := rngsWithoutDriverATS(`<domain><devices><rng><driver ats=""></driver></rng></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed rng = %+v", unnamed)
	}
	mixed := rngsWithoutDriverATS(`<domain><devices><rng model="virtio"><driver ats="on"></driver></rng><rng model="other"><driver ats=""></driver></rng><rng model="virtio"></rng></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "other" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if rngsWithoutDriverATS(`<domain><devices><rng model="virtio"><backend model="random"/></rng></devices></domain>`) != nil {
		t.Fatal("backend was treated as driver ats")
	}
	if rngsWithoutDriverATS(`<domain><devices><rng model="other"><driver iommu="maybe"></driver></rng></devices></domain>`) != nil {
		t.Fatal("model or iommu was treated as ats")
	}
	if rngsWithoutDriverATS(`<domain><devices><rng model="virtio"><backend><driver ats=""></driver></backend></rng></devices></domain>`) != nil {
		t.Fatal("nested ats was treated as the device ats")
	}
	if rngsWithoutDriverATS(`<domain><devices><crypto model="virtio"><driver ats=""></driver></crypto></devices></domain>`) != nil {
		t.Fatal("crypto was marked as an rng")
	}
	if rngsWithoutDriverATS(`<domain><rng model="virtio"><driver ats=""></driver></rng></domain>`) != nil {
		t.Fatal("rng outside devices was marked")
	}
	if rngsWithoutDriverATS("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if rngsWithoutDriverATS("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingRNGDriverATS(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRNGDriverATSs": []missingRNGDriverATS{{Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingrngdriverats", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明随机数设备驱动地址转换", "driver ats", "不改设备", "data-tip", "没有写明随机数设备驱动 IOMMU", "virtio", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "ats=\"") || strings.Contains(body, "maybe") {
		t.Fatal("rendered notice showed an ats value")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingrngdriverats", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些随机数设备已填写 driver ats") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "随机数设备驱动地址转换已写成 on 或 off，没有填写 ats，没有随机数设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
