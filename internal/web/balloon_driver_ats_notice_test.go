package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestBalloonsWithoutDriverATS(t *testing.T) {
	if balloonsWithoutDriverATS(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory balloon was marked")
	}
	if balloonsWithoutDriverATS(`<domain><devices><memballoon model="virtio"><address type="pci"></address></memballoon></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	if balloonsWithoutDriverATS(`<domain><devices><memballoon model="virtio"><driver></driver></memballoon></devices></domain>`) != nil {
		t.Fatal("omitted ats was marked")
	}
	for _, value := range []string{"on", "off", "ON", "Off", " on ", " off "} {
		if balloonsWithoutDriverATS(`<domain><devices><memballoon model="virtio"><driver ats="`+value+`"></driver></memballoon></devices></domain>`) != nil {
			t.Fatalf("usable driver ats %q was marked", value)
		}
	}
	blank := balloonsWithoutDriverATS(`<domain><devices><memballoon model="virtio"><driver ats=""></driver></memballoon></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio" {
		t.Fatalf("blank ats = %+v", blank)
	}
	spaces := balloonsWithoutDriverATS(`<domain><devices><memballoon model="xen"><driver ats="  "></driver></memballoon></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "xen" {
		t.Fatalf("space-only ats = %+v", spaces)
	}
	for _, value := range []string{"maybe", "yes", "true", "1", "enabled"} {
		got := balloonsWithoutDriverATS(`<domain><devices><memballoon model="virtio"><driver ats="` + value + `"></driver></memballoon></devices></domain>`)
		if len(got) != 1 || got[0].Model != "virtio" {
			t.Fatalf("unusable ats %q = %+v", value, got)
		}
	}
	unnamed := balloonsWithoutDriverATS(`<domain><devices><memballoon><driver ats=""></driver></memballoon></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed balloon = %+v", unnamed)
	}
	mixed := balloonsWithoutDriverATS(`<domain><devices><memballoon model="virtio"><driver ats="on"></driver></memballoon><memballoon model="xen"><driver ats=""></driver></memballoon><memballoon model="none"></memballoon></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "xen" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if balloonsWithoutDriverATS(`<domain><devices><memballoon model="virtio"><driver iommu="on"></driver></memballoon></devices></domain>`) != nil {
		t.Fatal("driver iommu was treated as driver ats")
	}
	if balloonsWithoutDriverATS(`<domain><devices><memballoon model="none"><driver packed="maybe"></driver></memballoon></devices></domain>`) != nil {
		t.Fatal("model or packed was treated as ats")
	}
	if balloonsWithoutDriverATS(`<domain><devices><memballoon model="virtio"><stats period="10"><driver ats=""></driver></stats></memballoon></devices></domain>`) != nil {
		t.Fatal("nested ats was treated as the balloon ats")
	}
	if balloonsWithoutDriverATS(`<domain><devices><sound model="ich9"><driver ats=""></driver></sound></devices></domain>`) != nil {
		t.Fatal("sound was marked as a balloon")
	}
	if balloonsWithoutDriverATS(`<domain><memballoon model="virtio"><driver ats=""></driver></memballoon></domain>`) != nil {
		t.Fatal("balloon outside devices was marked")
	}
	if balloonsWithoutDriverATS("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if balloonsWithoutDriverATS("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingBalloonDriverATS(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingBalloonDriverATSs": []missingBalloonDriverATS{{Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingballoondriverats", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存气球驱动地址转换", "driver ats", "不改气球", "data-tip", "没有写明内存气球驱动 IOMMU", "virtio", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "ats=\"") || strings.Contains(body, "maybe") {
		t.Fatal("rendered notice showed an ats value")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingballoondriverats", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些内存气球已填写 driver ats") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存气球驱动地址转换已写成 on 或 off，没有填写 ats，没有内存气球元素，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
