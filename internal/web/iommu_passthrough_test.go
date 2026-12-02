package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestIntelIOMMUWithoutPassthrough(t *testing.T) {
	if !intelIOMMUWithoutPassthrough(`<domain><devices><iommu model="intel"/></devices></domain>`) {
		t.Fatal("intel iommu without passthrough was not marked")
	}
	if !intelIOMMUWithoutPassthrough(`<domain><devices><iommu model="INTEL" passthrough=""/></devices></domain>`) {
		t.Fatal("uppercase intel iommu with blank passthrough was not marked")
	}
	if !intelIOMMUWithoutPassthrough(`<domain><devices><iommu model=" intel " passthrough="  "/></devices></domain>`) {
		t.Fatal("padded intel iommu with blank passthrough was not marked")
	}
	if !intelIOMMUWithoutPassthrough(`<domain><devices><iommu model="intel" passthrough="off"/></devices></domain>`) {
		t.Fatal("intel iommu with passthrough off was not marked")
	}
	if !intelIOMMUWithoutPassthrough(`<domain><devices><iommu model="intel" passthrough="maybe"/></devices></domain>`) {
		t.Fatal("intel iommu with other passthrough was not marked")
	}
	if !intelIOMMUWithoutPassthrough(`<domain><devices><iommu model="intel" dma_translation="on" caching_mode="on"/></devices></domain>`) {
		t.Fatal("intel iommu with only dma translation and caching mode was not marked")
	}
	if !intelIOMMUWithoutPassthrough(`<domain><devices><iommu model="virtio"/><iommu model="intel"/></devices></domain>`) {
		t.Fatal("a second intel iommu without passthrough was not marked")
	}
	if intelIOMMUWithoutPassthrough(`<domain><devices><iommu model="intel" passthrough="on"/></devices></domain>`) {
		t.Fatal("intel iommu with passthrough on was marked")
	}
	if intelIOMMUWithoutPassthrough(`<domain><devices><iommu model="INTEL" passthrough=" ON "/></devices></domain>`) {
		t.Fatal("padded passthrough on was marked")
	}
	if intelIOMMUWithoutPassthrough(`<domain><devices><iommu model="virtio"/></devices></domain>`) {
		t.Fatal("virtio iommu was marked")
	}
	if intelIOMMUWithoutPassthrough(`<domain><devices><iommu model="smmuv3" passthrough="off"/></devices></domain>`) {
		t.Fatal("smmuv3 iommu was marked")
	}
	if intelIOMMUWithoutPassthrough(`<domain><devices><iommu/></devices></domain>`) {
		t.Fatal("iommu without a model was marked")
	}
	if intelIOMMUWithoutPassthrough(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without an iommu was marked")
	}
	if intelIOMMUWithoutPassthrough(`<domain></domain>`) {
		t.Fatal("domain without devices was marked")
	}
	if intelIOMMUWithoutPassthrough("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if intelIOMMUWithoutPassthrough("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersIOMMUPassthrough(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"IOMMUPassthroughOff": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "iommupassthrough", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"IOMMU 没有打开直通模式", "passthrough", "不改设备", "data-tip", "intel", "直通"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "iommupassthrough", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "直通模式已写成 on") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
