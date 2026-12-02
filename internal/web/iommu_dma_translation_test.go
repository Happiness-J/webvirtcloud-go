package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestIntelIOMMUWithoutDMATranslation(t *testing.T) {
	if !intelIOMMUWithoutDMATranslation(`<domain><devices><iommu model="intel"/></devices></domain>`) {
		t.Fatal("intel iommu without dma_translation was not marked")
	}
	if !intelIOMMUWithoutDMATranslation(`<domain><devices><iommu model="INTEL" dma_translation=""/></devices></domain>`) {
		t.Fatal("uppercase intel iommu with blank dma_translation was not marked")
	}
	if !intelIOMMUWithoutDMATranslation(`<domain><devices><iommu model=" intel " dma_translation="  "/></devices></domain>`) {
		t.Fatal("padded intel iommu with blank dma_translation was not marked")
	}
	if !intelIOMMUWithoutDMATranslation(`<domain><devices><iommu model="intel" dma_translation="off"/></devices></domain>`) {
		t.Fatal("intel iommu with dma_translation off was not marked")
	}
	if !intelIOMMUWithoutDMATranslation(`<domain><devices><iommu model="intel" dma_translation="maybe"/></devices></domain>`) {
		t.Fatal("intel iommu with other dma_translation was not marked")
	}
	if !intelIOMMUWithoutDMATranslation(`<domain><devices><iommu model="intel" caching_mode="on" aw_bits="48"/></devices></domain>`) {
		t.Fatal("intel iommu with only caching mode and aw_bits was not marked")
	}
	if !intelIOMMUWithoutDMATranslation(`<domain><devices><iommu model="virtio"/><iommu model="intel"/></devices></domain>`) {
		t.Fatal("a second intel iommu without dma_translation was not marked")
	}
	if intelIOMMUWithoutDMATranslation(`<domain><devices><iommu model="intel" dma_translation="on"/></devices></domain>`) {
		t.Fatal("intel iommu with dma_translation on was marked")
	}
	if intelIOMMUWithoutDMATranslation(`<domain><devices><iommu model="INTEL" dma_translation=" ON "/></devices></domain>`) {
		t.Fatal("padded dma_translation on was marked")
	}
	if intelIOMMUWithoutDMATranslation(`<domain><devices><iommu model="virtio"/></devices></domain>`) {
		t.Fatal("virtio iommu was marked")
	}
	if intelIOMMUWithoutDMATranslation(`<domain><devices><iommu model="smmuv3" dma_translation="off"/></devices></domain>`) {
		t.Fatal("smmuv3 iommu was marked")
	}
	if intelIOMMUWithoutDMATranslation(`<domain><devices><iommu/></devices></domain>`) {
		t.Fatal("iommu without a model was marked")
	}
	if intelIOMMUWithoutDMATranslation(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without an iommu was marked")
	}
	if intelIOMMUWithoutDMATranslation(`<domain></domain>`) {
		t.Fatal("domain without devices was marked")
	}
	if intelIOMMUWithoutDMATranslation("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if intelIOMMUWithoutDMATranslation("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersIOMMUDMATranslation(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"IOMMUDMATranslationOff": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "iommudmatranslation", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"IOMMU 没有打开地址翻译", "dma_translation", "不改设备", "data-tip", "intel", "地址翻译"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "iommudmatranslation", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "地址翻译已写成 on") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
