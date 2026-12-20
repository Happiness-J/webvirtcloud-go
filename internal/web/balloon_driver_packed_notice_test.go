package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestBalloonsWithoutDriverPacked(t *testing.T) {
	if balloonsWithoutDriverPacked(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory balloon was marked")
	}
	if balloonsWithoutDriverPacked(`<domain><devices><memballoon model="virtio"><address type="pci"></address></memballoon></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	if balloonsWithoutDriverPacked(`<domain><devices><memballoon model="virtio"><driver></driver></memballoon></devices></domain>`) != nil {
		t.Fatal("omitted packed was marked")
	}
	for _, value := range []string{"on", "off", "ON", "Off", " on ", " off "} {
		if balloonsWithoutDriverPacked(`<domain><devices><memballoon model="virtio"><driver packed="`+value+`"></driver></memballoon></devices></domain>`) != nil {
			t.Fatalf("usable driver packed %q was marked", value)
		}
	}
	blank := balloonsWithoutDriverPacked(`<domain><devices><memballoon model="virtio"><driver packed=""></driver></memballoon></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio" {
		t.Fatalf("blank packed = %+v", blank)
	}
	spaces := balloonsWithoutDriverPacked(`<domain><devices><memballoon model="xen"><driver packed="  "></driver></memballoon></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "xen" {
		t.Fatalf("space-only packed = %+v", spaces)
	}
	for _, value := range []string{"maybe", "yes", "true", "1", "enabled"} {
		got := balloonsWithoutDriverPacked(`<domain><devices><memballoon model="virtio"><driver packed="` + value + `"></driver></memballoon></devices></domain>`)
		if len(got) != 1 || got[0].Model != "virtio" {
			t.Fatalf("unusable packed %q = %+v", value, got)
		}
	}
	unnamed := balloonsWithoutDriverPacked(`<domain><devices><memballoon><driver packed=""></driver></memballoon></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed balloon = %+v", unnamed)
	}
	mixed := balloonsWithoutDriverPacked(`<domain><devices><memballoon model="virtio"><driver packed="on"></driver></memballoon><memballoon model="xen"><driver packed=""></driver></memballoon><memballoon model="none"></memballoon></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "xen" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if balloonsWithoutDriverPacked(`<domain><devices><memballoon model="virtio"><driver ats="on"></driver></memballoon></devices></domain>`) != nil {
		t.Fatal("driver address translation was treated as driver packed")
	}
	if balloonsWithoutDriverPacked(`<domain><devices><memballoon model="none"><driver page_per_vq="maybe"></driver></memballoon></devices></domain>`) != nil {
		t.Fatal("model or page_per_vq was treated as packed")
	}
	if balloonsWithoutDriverPacked(`<domain><devices><memballoon model="virtio"><stpacked period="10"><driver packed=""></driver></stpacked></memballoon></devices></domain>`) != nil {
		t.Fatal("nested packed was treated as the balloon packed")
	}
	if balloonsWithoutDriverPacked(`<domain><devices><sound model="ich9"><driver packed=""></driver></sound></devices></domain>`) != nil {
		t.Fatal("sound was marked as a balloon")
	}
	if balloonsWithoutDriverPacked(`<domain><memballoon model="virtio"><driver packed=""></driver></memballoon></domain>`) != nil {
		t.Fatal("balloon outside devices was marked")
	}
	if balloonsWithoutDriverPacked("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if balloonsWithoutDriverPacked("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingBalloonDriverPacked(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingBalloonDriverPackeds": []missingBalloonDriverPacked{{Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingballoondriverpacked", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存气球驱动打包", "driver packed", "不改气球", "data-tip", "没有写明内存气球驱动地址转换", "virtio", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "packed=\"") || strings.Contains(body, "maybe") {
		t.Fatal("rendered notice showed an packed value")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingballoondriverpacked", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些内存气球已填写 driver packed") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存气球驱动打包已写成 on 或 off，没有填写 packed，没有内存气球元素，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
