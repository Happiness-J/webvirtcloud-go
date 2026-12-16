package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestBalloonsWithoutDriverIOMMU(t *testing.T) {
	if balloonsWithoutDriverIOMMU(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory balloon was marked")
	}
	if balloonsWithoutDriverIOMMU(`<domain><devices><memballoon model="virtio"><address type="pci"></address></memballoon></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	if balloonsWithoutDriverIOMMU(`<domain><devices><memballoon model="virtio"><driver></driver></memballoon></devices></domain>`) != nil {
		t.Fatal("omitted iommu was marked")
	}
	for _, value := range []string{"on", "off", "ON", "Off", " on ", " off "} {
		if balloonsWithoutDriverIOMMU(`<domain><devices><memballoon model="virtio"><driver iommu="`+value+`"></driver></memballoon></devices></domain>`) != nil {
			t.Fatalf("usable driver iommu %q was marked", value)
		}
	}
	blank := balloonsWithoutDriverIOMMU(`<domain><devices><memballoon model="virtio"><driver iommu=""></driver></memballoon></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio" {
		t.Fatalf("blank iommu = %+v", blank)
	}
	spaces := balloonsWithoutDriverIOMMU(`<domain><devices><memballoon model="xen"><driver iommu="  "></driver></memballoon></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "xen" {
		t.Fatalf("space-only iommu = %+v", spaces)
	}
	for _, value := range []string{"maybe", "yes", "true", "1", "enabled"} {
		got := balloonsWithoutDriverIOMMU(`<domain><devices><memballoon model="virtio"><driver iommu="` + value + `"></driver></memballoon></devices></domain>`)
		if len(got) != 1 || got[0].Model != "virtio" {
			t.Fatalf("unusable iommu %q = %+v", value, got)
		}
	}
	unnamed := balloonsWithoutDriverIOMMU(`<domain><devices><memballoon><driver iommu=""></driver></memballoon></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed balloon = %+v", unnamed)
	}
	mixed := balloonsWithoutDriverIOMMU(`<domain><devices><memballoon model="virtio"><driver iommu="on"></driver></memballoon><memballoon model="xen"><driver iommu=""></driver></memballoon><memballoon model="none"></memballoon></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "xen" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if balloonsWithoutDriverIOMMU(`<domain><devices><memballoon model="virtio"><address type="pci"></address></memballoon></devices></domain>`) != nil {
		t.Fatal("address type was treated as driver iommu")
	}
	if balloonsWithoutDriverIOMMU(`<domain><devices><memballoon model="none"><driver packed="maybe"></driver></memballoon></devices></domain>`) != nil {
		t.Fatal("model or packed was treated as iommu")
	}
	if balloonsWithoutDriverIOMMU(`<domain><devices><memballoon model="virtio"><stats period="10"><driver iommu=""></driver></stats></memballoon></devices></domain>`) != nil {
		t.Fatal("nested iommu was treated as the balloon iommu")
	}
	if balloonsWithoutDriverIOMMU(`<domain><devices><sound model="ich9"><driver iommu=""></driver></sound></devices></domain>`) != nil {
		t.Fatal("sound was marked as a balloon")
	}
	if balloonsWithoutDriverIOMMU(`<domain><memballoon model="virtio"><driver iommu=""></driver></memballoon></domain>`) != nil {
		t.Fatal("balloon outside devices was marked")
	}
	if balloonsWithoutDriverIOMMU("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if balloonsWithoutDriverIOMMU("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingBalloonDriverIOMMU(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingBalloonDriverIOMMUs": []missingBalloonDriverIOMMU{{Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingballoondriveriommu", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存气球驱动 IOMMU", "driver iommu", "不改气球", "data-tip", "没有写明内存气球地址", "virtio", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "iommu=\"") || strings.Contains(body, "maybe") {
		t.Fatal("rendered notice showed an iommu value")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingballoondriveriommu", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些内存气球已填写 driver iommu") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存气球驱动 IOMMU 已写成 on 或 off，没有填写 iommu，没有内存气球元素，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
