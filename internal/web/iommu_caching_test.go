package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestIntelIOMMUWithoutCachingMode(t *testing.T) {
	if !intelIOMMUWithoutCachingMode(`<domain><devices><iommu model="intel"/></devices></domain>`) {
		t.Fatal("intel iommu without caching_mode was not marked")
	}
	if !intelIOMMUWithoutCachingMode(`<domain><devices><iommu model="INTEL" caching_mode=""/></devices></domain>`) {
		t.Fatal("uppercase intel iommu with blank caching_mode was not marked")
	}
	if !intelIOMMUWithoutCachingMode(`<domain><devices><iommu model=" intel " caching_mode="  "/></devices></domain>`) {
		t.Fatal("padded intel iommu with blank caching_mode was not marked")
	}
	if !intelIOMMUWithoutCachingMode(`<domain><devices><iommu model="intel" caching_mode="off"/></devices></domain>`) {
		t.Fatal("intel iommu with caching_mode off was not marked")
	}
	if !intelIOMMUWithoutCachingMode(`<domain><devices><iommu model="intel" caching_mode="maybe"/></devices></domain>`) {
		t.Fatal("intel iommu with other caching_mode was not marked")
	}
	if !intelIOMMUWithoutCachingMode(`<domain><devices><iommu model="intel" intremap="on"/></devices></domain>`) {
		t.Fatal("intel iommu with only intremap on was not marked")
	}
	if !intelIOMMUWithoutCachingMode(`<domain><devices><iommu model="virtio"/><iommu model="intel"/></devices></domain>`) {
		t.Fatal("a second intel iommu without caching_mode was not marked")
	}
	if intelIOMMUWithoutCachingMode(`<domain><devices><iommu model="intel" caching_mode="on"/></devices></domain>`) {
		t.Fatal("intel iommu with caching_mode on was marked")
	}
	if intelIOMMUWithoutCachingMode(`<domain><devices><iommu model="INTEL" caching_mode=" ON "/></devices></domain>`) {
		t.Fatal("padded caching_mode on was marked")
	}
	if intelIOMMUWithoutCachingMode(`<domain><devices><iommu model="virtio"/></devices></domain>`) {
		t.Fatal("a virtio iommu was marked")
	}
	if intelIOMMUWithoutCachingMode(`<domain><devices><iommu model="smmuv3" caching_mode="off"/></devices></domain>`) {
		t.Fatal("an smmuv3 iommu was marked")
	}
	if intelIOMMUWithoutCachingMode(`<domain><devices><iommu/></devices></domain>`) {
		t.Fatal("an iommu without a model was marked")
	}
	if intelIOMMUWithoutCachingMode(`<domain><devices></devices></domain>`) {
		t.Fatal("a guest without an iommu was marked")
	}
	if intelIOMMUWithoutCachingMode(`<domain></domain>`) {
		t.Fatal("missing devices were marked")
	}
	if intelIOMMUWithoutCachingMode("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if intelIOMMUWithoutCachingMode("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersIOMMUCachingMode(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"IOMMUCachingModeOff": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "iommucaching", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"IOMMU 没有打开缓存模式", "caching_mode", "on", "不改设备", "data-tip", "intel", "缓存"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "iommucaching", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "缓存模式已写成 on") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
