package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestSoundsWithoutPagePerVQ(t *testing.T) {
	if soundsWithoutPagePerVQ(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a sound device was marked")
	}
	if soundsWithoutPagePerVQ(`<domain><devices><sound model="ich9"><audio id="1"/></sound></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	if soundsWithoutPagePerVQ(`<domain><devices><sound model="ich9"><driver></driver></sound></devices></domain>`) != nil {
		t.Fatal("omitted page_per_vq was marked")
	}
	for _, value := range []string{"on", "off", "ON", "Off", " on ", " off "} {
		if soundsWithoutPagePerVQ(`<domain><devices><sound model="ich9"><driver page_per_vq="`+value+`"></driver></sound></devices></domain>`) != nil {
			t.Fatalf("usable page_per_vq %q was marked", value)
		}
	}
	blank := soundsWithoutPagePerVQ(`<domain><devices><sound model="ich9"><driver page_per_vq=""></driver></sound></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "ich9" {
		t.Fatalf("blank page_per_vq = %+v", blank)
	}
	spaces := soundsWithoutPagePerVQ(`<domain><devices><sound model="virtio"><driver page_per_vq="  "></driver></sound></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "virtio" {
		t.Fatalf("space-only page_per_vq = %+v", spaces)
	}
	for _, value := range []string{"maybe", "yes", "true", "1", "enabled"} {
		got := soundsWithoutPagePerVQ(`<domain><devices><sound model="ich9"><driver page_per_vq="` + value + `"></driver></sound></devices></domain>`)
		if len(got) != 1 || got[0].Model != "ich9" {
			t.Fatalf("unusable page_per_vq %q = %+v", value, got)
		}
	}
	unnamed := soundsWithoutPagePerVQ(`<domain><devices><sound><driver page_per_vq=""></driver></sound></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed sound = %+v", unnamed)
	}
	mixed := soundsWithoutPagePerVQ(`<domain><devices><sound model="ich9"><driver page_per_vq="on"></driver></sound><sound model="ac97"><driver page_per_vq=""></driver></sound><sound model="ich6"></sound></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "ac97" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if soundsWithoutPagePerVQ(`<domain><devices><sound model="ich9"><driver iommu="on"></driver></sound></devices></domain>`) != nil {
		t.Fatal("driver iommu was treated as page_per_vq")
	}
	if soundsWithoutPagePerVQ(`<domain><devices><sound model="ac97"><driver packed="maybe"></driver></sound></devices></domain>`) != nil {
		t.Fatal("packed was treated as page_per_vq")
	}
	if soundsWithoutPagePerVQ(`<domain><devices><sound model="ich9"><codec type="duplex"><driver page_per_vq=""></driver></codec></sound></devices></domain>`) != nil {
		t.Fatal("nested page_per_vq was treated as the device page_per_vq")
	}
	if soundsWithoutPagePerVQ(`<domain><devices><rng model="virtio"><driver page_per_vq=""></driver></rng></devices></domain>`) != nil {
		t.Fatal("rng was marked as a sound device")
	}
	if soundsWithoutPagePerVQ(`<domain><sound model="ich9"><driver page_per_vq=""></driver></sound></domain>`) != nil {
		t.Fatal("sound outside devices was marked")
	}
	if soundsWithoutPagePerVQ("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if soundsWithoutPagePerVQ("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingSoundPagePerVQ(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingSoundPagePerVQs": []missingSoundPagePerVQ{{Model: "ich9"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsoundpagepervq", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明声卡按队列分页", "page_per_vq", "不改声卡", "data-tip", "没有写明声卡驱动 IOMMU", "ich9", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "page_per_vq=\"") || strings.Contains(body, "maybe") {
		t.Fatal("rendered notice showed a page_per_vq value")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsoundpagepervq", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些声卡已填写 driver page_per_vq") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "声卡按队列分页已写成 on 或 off，没有填写 page_per_vq，没有声卡，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
