package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestSoundsWithoutDriverIOMMU(t *testing.T) {
	if soundsWithoutDriverIOMMU(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a sound device was marked")
	}
	if soundsWithoutDriverIOMMU(`<domain><devices><sound model="ich9"><audio id="1"/></sound></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	if soundsWithoutDriverIOMMU(`<domain><devices><sound model="ich9"><driver></driver></sound></devices></domain>`) != nil {
		t.Fatal("omitted iommu was marked")
	}
	for _, value := range []string{"on", "off", "ON", "Off", " on ", " off "} {
		if soundsWithoutDriverIOMMU(`<domain><devices><sound model="ich9"><driver iommu="`+value+`"></driver></sound></devices></domain>`) != nil {
			t.Fatalf("usable driver iommu %q was marked", value)
		}
	}
	blank := soundsWithoutDriverIOMMU(`<domain><devices><sound model="ich9"><driver iommu=""></driver></sound></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "ich9" {
		t.Fatalf("blank iommu = %+v", blank)
	}
	spaces := soundsWithoutDriverIOMMU(`<domain><devices><sound model="virtio"><driver iommu="  "></driver></sound></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "virtio" {
		t.Fatalf("space-only iommu = %+v", spaces)
	}
	for _, value := range []string{"maybe", "yes", "true", "1", "enabled"} {
		got := soundsWithoutDriverIOMMU(`<domain><devices><sound model="ich9"><driver iommu="` + value + `"></driver></sound></devices></domain>`)
		if len(got) != 1 || got[0].Model != "ich9" {
			t.Fatalf("unusable iommu %q = %+v", value, got)
		}
	}
	unnamed := soundsWithoutDriverIOMMU(`<domain><devices><sound><driver iommu=""></driver></sound></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed sound = %+v", unnamed)
	}
	mixed := soundsWithoutDriverIOMMU(`<domain><devices><sound model="ich9"><driver iommu="on"></driver></sound><sound model="ac97"><driver iommu=""></driver></sound><sound model="ich6"></sound></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "ac97" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if soundsWithoutDriverIOMMU(`<domain><devices><sound model="ich9"><audio id="1"/></sound></devices></domain>`) != nil {
		t.Fatal("audio backend was treated as driver iommu")
	}
	if soundsWithoutDriverIOMMU(`<domain><devices><sound model="ac97"><driver packed="maybe"></driver></sound></devices></domain>`) != nil {
		t.Fatal("model or packed was treated as iommu")
	}
	if soundsWithoutDriverIOMMU(`<domain><devices><sound model="ich9"><codec type="duplex"><driver iommu=""></driver></codec></sound></devices></domain>`) != nil {
		t.Fatal("nested iommu was treated as the device iommu")
	}
	if soundsWithoutDriverIOMMU(`<domain><devices><rng model="virtio"><driver iommu=""></driver></rng></devices></domain>`) != nil {
		t.Fatal("rng was marked as a sound device")
	}
	if soundsWithoutDriverIOMMU(`<domain><sound model="ich9"><driver iommu=""></driver></sound></domain>`) != nil {
		t.Fatal("sound outside devices was marked")
	}
	if soundsWithoutDriverIOMMU("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if soundsWithoutDriverIOMMU("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingSoundDriverIOMMU(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingSoundDriverIOMMUs": []missingSoundDriverIOMMU{{Model: "ich9"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsounddriveriommu", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明声卡驱动 IOMMU", "driver iommu", "不改声卡", "data-tip", "没有写明声卡音频后端", "ich9", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "iommu=\"") || strings.Contains(body, "maybe") {
		t.Fatal("rendered notice showed an iommu value")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsounddriveriommu", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些声卡已填写 driver iommu") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "声卡驱动 IOMMU 已写成 on 或 off，没有填写 iommu，没有声卡，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
