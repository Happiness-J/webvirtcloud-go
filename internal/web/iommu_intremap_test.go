package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestIntelIOMMUWithoutIntremap(t *testing.T) {
	if !intelIOMMUWithoutIntremap(`<domain><devices><iommu model="intel"/></devices></domain>`) {
		t.Fatal("intel iommu without intremap was not marked")
	}
	if !intelIOMMUWithoutIntremap(`<domain><devices><iommu model="INTEL" intremap=""/></devices></domain>`) {
		t.Fatal("uppercase intel iommu with blank intremap was not marked")
	}
	if !intelIOMMUWithoutIntremap(`<domain><devices><iommu model=" intel " intremap="  "/></devices></domain>`) {
		t.Fatal("padded intel iommu with blank intremap was not marked")
	}
	if !intelIOMMUWithoutIntremap(`<domain><devices><iommu model="intel" intremap="off"/></devices></domain>`) {
		t.Fatal("intel iommu with intremap off was not marked")
	}
	if !intelIOMMUWithoutIntremap(`<domain><devices><iommu model="intel" intremap="maybe"/></devices></domain>`) {
		t.Fatal("intel iommu with other intremap was not marked")
	}
	if !intelIOMMUWithoutIntremap(`<domain><devices><iommu model="virtio"/><iommu model="intel"/></devices></domain>`) {
		t.Fatal("a second intel iommu without intremap was not marked")
	}
	if intelIOMMUWithoutIntremap(`<domain><devices><iommu model="intel" intremap="on"/></devices></domain>`) {
		t.Fatal("intel iommu with intremap on was marked")
	}
	if intelIOMMUWithoutIntremap(`<domain><devices><iommu model="INTEL" intremap=" ON "/></devices></domain>`) {
		t.Fatal("padded intremap on was marked")
	}
	if intelIOMMUWithoutIntremap(`<domain><devices><iommu model="virtio"/></devices></domain>`) {
		t.Fatal("a virtio iommu was marked")
	}
	if intelIOMMUWithoutIntremap(`<domain><devices><iommu model="smmuv3" intremap="off"/></devices></domain>`) {
		t.Fatal("an smmuv3 iommu was marked")
	}
	if intelIOMMUWithoutIntremap(`<domain><devices><iommu/></devices></domain>`) {
		t.Fatal("an iommu without a model was marked")
	}
	if intelIOMMUWithoutIntremap(`<domain><devices></devices></domain>`) {
		t.Fatal("a guest without an iommu was marked")
	}
	if intelIOMMUWithoutIntremap(`<domain></domain>`) {
		t.Fatal("missing devices were marked")
	}
	if intelIOMMUWithoutIntremap("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if intelIOMMUWithoutIntremap("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersIOMMUIntremap(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"IOMMUIntremapOff": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "iommuintremap", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"IOMMU 没有打开中断重映射", "intremap", "on", "不改设备", "data-tip", "intel", "软件"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "iommuintremap", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "中断重映射已写成 on") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
