package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestSoundsWithoutDriverPacked(t *testing.T) {
	if soundsWithoutDriverPacked(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a sound device was marked")
	}
	if soundsWithoutDriverPacked(`<domain><devices><sound model="ich9"><audio id="1"/></sound></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	if soundsWithoutDriverPacked(`<domain><devices><sound model="ich9"><driver></driver></sound></devices></domain>`) != nil {
		t.Fatal("omitted packed was marked")
	}
	for _, value := range []string{"on", "off", "ON", "Off", " on ", " off "} {
		if soundsWithoutDriverPacked(`<domain><devices><sound model="ich9"><driver packed="`+value+`"></driver></sound></devices></domain>`) != nil {
			t.Fatalf("usable driver packed %q was marked", value)
		}
	}
	blank := soundsWithoutDriverPacked(`<domain><devices><sound model="ich9"><driver packed=""></driver></sound></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "ich9" {
		t.Fatalf("blank packed = %+v", blank)
	}
	spaces := soundsWithoutDriverPacked(`<domain><devices><sound model="virtio"><driver packed="  "></driver></sound></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "virtio" {
		t.Fatalf("space-only packed = %+v", spaces)
	}
	for _, value := range []string{"maybe", "yes", "true", "1", "enabled"} {
		got := soundsWithoutDriverPacked(`<domain><devices><sound model="ich9"><driver packed="` + value + `"></driver></sound></devices></domain>`)
		if len(got) != 1 || got[0].Model != "ich9" {
			t.Fatalf("unusable packed %q = %+v", value, got)
		}
	}
	unnamed := soundsWithoutDriverPacked(`<domain><devices><sound><driver packed=""></driver></sound></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed sound = %+v", unnamed)
	}
	mixed := soundsWithoutDriverPacked(`<domain><devices><sound model="ich9"><driver packed="on"></driver></sound><sound model="ac97"><driver packed=""></driver></sound><sound model="ich6"></sound></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "ac97" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if soundsWithoutDriverPacked(`<domain><devices><sound model="ich9"><driver iommu="on"></driver></sound></devices></domain>`) != nil {
		t.Fatal("driver iommu was treated as driver packed")
	}
	if soundsWithoutDriverPacked(`<domain><devices><sound model="ac97"><driver page_per_vq="maybe"></driver></sound></devices></domain>`) != nil {
		t.Fatal("model or page_per_vq was treated as packed")
	}
	if soundsWithoutDriverPacked(`<domain><devices><sound model="ich9"><codec type="duplex"><driver packed=""></driver></codec></sound></devices></domain>`) != nil {
		t.Fatal("nested packed was treated as the device packed")
	}
	if soundsWithoutDriverPacked(`<domain><devices><rng model="virtio"><driver packed=""></driver></rng></devices></domain>`) != nil {
		t.Fatal("rng was marked as a sound device")
	}
	if soundsWithoutDriverPacked(`<domain><sound model="ich9"><driver packed=""></driver></sound></domain>`) != nil {
		t.Fatal("sound outside devices was marked")
	}
	if soundsWithoutDriverPacked("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if soundsWithoutDriverPacked("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingSoundDriverPacked(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingSoundDriverPackeds": []missingSoundDriverPacked{{Model: "ich9"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsounddriverpacked", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明声卡驱动打包", "driver packed", "不改声卡", "data-tip", "没有写明声卡驱动 IOMMU", "ich9", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "packed=\"") || strings.Contains(body, "maybe") {
		t.Fatal("rendered notice showed an packed value")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsounddriverpacked", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些声卡已填写 driver packed") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "声卡驱动打包已写成 on 或 off，没有填写 packed，没有声卡，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
