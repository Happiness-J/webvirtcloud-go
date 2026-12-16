package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestSoundsWithoutDriverATS(t *testing.T) {
	if soundsWithoutDriverATS(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a sound device was marked")
	}
	if soundsWithoutDriverATS(`<domain><devices><sound model="ich9"><audio id="1"/></sound></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	if soundsWithoutDriverATS(`<domain><devices><sound model="ich9"><driver></driver></sound></devices></domain>`) != nil {
		t.Fatal("omitted ats was marked")
	}
	for _, value := range []string{"on", "off", "ON", "Off", " on ", " off "} {
		if soundsWithoutDriverATS(`<domain><devices><sound model="ich9"><driver ats="`+value+`"></driver></sound></devices></domain>`) != nil {
			t.Fatalf("usable driver ats %q was marked", value)
		}
	}
	blank := soundsWithoutDriverATS(`<domain><devices><sound model="ich9"><driver ats=""></driver></sound></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "ich9" {
		t.Fatalf("blank ats = %+v", blank)
	}
	spaces := soundsWithoutDriverATS(`<domain><devices><sound model="virtio"><driver ats="  "></driver></sound></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "virtio" {
		t.Fatalf("space-only ats = %+v", spaces)
	}
	for _, value := range []string{"maybe", "yes", "true", "1", "enabled"} {
		got := soundsWithoutDriverATS(`<domain><devices><sound model="ich9"><driver ats="` + value + `"></driver></sound></devices></domain>`)
		if len(got) != 1 || got[0].Model != "ich9" {
			t.Fatalf("unusable ats %q = %+v", value, got)
		}
	}
	unnamed := soundsWithoutDriverATS(`<domain><devices><sound><driver ats=""></driver></sound></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed sound = %+v", unnamed)
	}
	mixed := soundsWithoutDriverATS(`<domain><devices><sound model="ich9"><driver ats="on"></driver></sound><sound model="ac97"><driver ats=""></driver></sound><sound model="ich6"></sound></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "ac97" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if soundsWithoutDriverATS(`<domain><devices><sound model="ich9"><driver iommu="on"></driver></sound></devices></domain>`) != nil {
		t.Fatal("driver iommu was treated as driver ats")
	}
	if soundsWithoutDriverATS(`<domain><devices><sound model="ac97"><driver packed="maybe"></driver></sound></devices></domain>`) != nil {
		t.Fatal("model or packed was treated as ats")
	}
	if soundsWithoutDriverATS(`<domain><devices><sound model="ich9"><codec type="duplex"><driver ats=""></driver></codec></sound></devices></domain>`) != nil {
		t.Fatal("nested ats was treated as the device ats")
	}
	if soundsWithoutDriverATS(`<domain><devices><rng model="virtio"><driver ats=""></driver></rng></devices></domain>`) != nil {
		t.Fatal("rng was marked as a sound device")
	}
	if soundsWithoutDriverATS(`<domain><sound model="ich9"><driver ats=""></driver></sound></domain>`) != nil {
		t.Fatal("sound outside devices was marked")
	}
	if soundsWithoutDriverATS("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if soundsWithoutDriverATS("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingSoundDriverATS(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingSoundDriverATSs": []missingSoundDriverATS{{Model: "ich9"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsounddriverats", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明声卡驱动地址转换", "driver ats", "不改声卡", "data-tip", "没有写明声卡驱动 IOMMU", "ich9", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "ats=\"") || strings.Contains(body, "maybe") {
		t.Fatal("rendered notice showed an ats value")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsounddriverats", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些声卡已填写 driver ats") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "声卡驱动地址转换已写成 on 或 off，没有填写 ats，没有声卡，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
