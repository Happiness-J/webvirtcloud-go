package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestBalloonsWithoutPagePerVQ(t *testing.T) {
	if balloonsWithoutPagePerVQ(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory balloon was marked")
	}
	if balloonsWithoutPagePerVQ(`<domain><devices><memballoon model="virtio"><address type="pci"></address></memballoon></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	if balloonsWithoutPagePerVQ(`<domain><devices><memballoon model="virtio"><driver></driver></memballoon></devices></domain>`) != nil {
		t.Fatal("omitted page_per_vq was marked")
	}
	for _, value := range []string{"on", "off", "ON", "Off", " on ", " off "} {
		if balloonsWithoutPagePerVQ(`<domain><devices><memballoon model="virtio"><driver page_per_vq="`+value+`"></driver></memballoon></devices></domain>`) != nil {
			t.Fatalf("usable page_per_vq %q was marked", value)
		}
	}
	blank := balloonsWithoutPagePerVQ(`<domain><devices><memballoon model="virtio"><driver page_per_vq=""></driver></memballoon></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio" {
		t.Fatalf("blank page_per_vq = %+v", blank)
	}
	spaces := balloonsWithoutPagePerVQ(`<domain><devices><memballoon model="xen"><driver page_per_vq="  "></driver></memballoon></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "xen" {
		t.Fatalf("space-only page_per_vq = %+v", spaces)
	}
	for _, value := range []string{"maybe", "yes", "true", "1", "enabled"} {
		got := balloonsWithoutPagePerVQ(`<domain><devices><memballoon model="virtio"><driver page_per_vq="` + value + `"></driver></memballoon></devices></domain>`)
		if len(got) != 1 || got[0].Model != "virtio" {
			t.Fatalf("unusable page_per_vq %q = %+v", value, got)
		}
	}
	unnamed := balloonsWithoutPagePerVQ(`<domain><devices><memballoon><driver page_per_vq=""></driver></memballoon></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed balloon = %+v", unnamed)
	}
	mixed := balloonsWithoutPagePerVQ(`<domain><devices><memballoon model="virtio"><driver page_per_vq="on"></driver></memballoon><memballoon model="xen"><driver page_per_vq=""></driver></memballoon><memballoon model="none"></memballoon></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "xen" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if balloonsWithoutPagePerVQ(`<domain><devices><memballoon model="virtio"><driver iommu="on"></driver></memballoon></devices></domain>`) != nil {
		t.Fatal("driver iommu was treated as page_per_vq")
	}
	if balloonsWithoutPagePerVQ(`<domain><devices><memballoon model="none"><driver packed="maybe"></driver></memballoon></devices></domain>`) != nil {
		t.Fatal("model or packed was treated as page_per_vq")
	}
	if balloonsWithoutPagePerVQ(`<domain><devices><memballoon model="virtio"><stats period="10"><driver page_per_vq=""></driver></stats></memballoon></devices></domain>`) != nil {
		t.Fatal("nested page_per_vq was treated as the balloon page_per_vq")
	}
	if balloonsWithoutPagePerVQ(`<domain><devices><sound model="ich9"><driver page_per_vq=""></driver></sound></devices></domain>`) != nil {
		t.Fatal("sound was marked as a balloon")
	}
	if balloonsWithoutPagePerVQ(`<domain><memballoon model="virtio"><driver page_per_vq=""></driver></memballoon></domain>`) != nil {
		t.Fatal("balloon outside devices was marked")
	}
	if balloonsWithoutPagePerVQ("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if balloonsWithoutPagePerVQ("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingBalloonPagePerVQ(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingBalloonPagePerVQs": []missingBalloonPagePerVQ{{Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingballoonpagepervq", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存气球按队列分页", "page_per_vq", "不改气球", "data-tip", "没有写明内存气球驱动 IOMMU", "virtio", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "page_per_vq=\"") || strings.Contains(body, "maybe") {
		t.Fatal("rendered notice showed a page_per_vq value")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingballoonpagepervq", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些内存气球已填写 driver page_per_vq") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存气球按队列分页已写成 on 或 off，没有填写 page_per_vq，没有内存气球元素，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
