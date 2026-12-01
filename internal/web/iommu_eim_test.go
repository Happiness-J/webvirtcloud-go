package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestIntelIOMMUWithoutEIM(t *testing.T) {
	if !intelIOMMUWithoutEIM(`<domain><devices><iommu model="intel"/></devices></domain>`) {
		t.Fatal("intel iommu without eim was not marked")
	}
	if !intelIOMMUWithoutEIM(`<domain><devices><iommu model="INTEL" eim=""/></devices></domain>`) {
		t.Fatal("uppercase intel iommu with blank eim was not marked")
	}
	if !intelIOMMUWithoutEIM(`<domain><devices><iommu model=" intel " eim="  "/></devices></domain>`) {
		t.Fatal("padded intel iommu with blank eim was not marked")
	}
	if !intelIOMMUWithoutEIM(`<domain><devices><iommu model="intel" eim="off"/></devices></domain>`) {
		t.Fatal("intel iommu with eim off was not marked")
	}
	if !intelIOMMUWithoutEIM(`<domain><devices><iommu model="intel" eim="maybe"/></devices></domain>`) {
		t.Fatal("intel iommu with other eim was not marked")
	}
	if !intelIOMMUWithoutEIM(`<domain><devices><iommu model="intel" intremap="on" iotlb="on"/></devices></domain>`) {
		t.Fatal("intel iommu with only intremap and iotlb on was not marked")
	}
	if !intelIOMMUWithoutEIM(`<domain><devices><iommu model="virtio"/><iommu model="intel"/></devices></domain>`) {
		t.Fatal("a second intel iommu without eim was not marked")
	}
	if intelIOMMUWithoutEIM(`<domain><devices><iommu model="intel" eim="on"/></devices></domain>`) {
		t.Fatal("intel iommu with eim on was marked")
	}
	if intelIOMMUWithoutEIM(`<domain><devices><iommu model="INTEL" eim=" ON "/></devices></domain>`) {
		t.Fatal("padded eim on was marked")
	}
	if intelIOMMUWithoutEIM(`<domain><devices><iommu model="virtio"/></devices></domain>`) {
		t.Fatal("virtio iommu was marked")
	}
	if intelIOMMUWithoutEIM(`<domain><devices><iommu model="smmuv3" eim="off"/></devices></domain>`) {
		t.Fatal("smmuv3 iommu was marked")
	}
	if intelIOMMUWithoutEIM(`<domain><devices><iommu/></devices></domain>`) {
		t.Fatal("iommu without a model was marked")
	}
	if intelIOMMUWithoutEIM(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without an iommu was marked")
	}
	if intelIOMMUWithoutEIM(`<domain></domain>`) {
		t.Fatal("domain without devices was marked")
	}
	if intelIOMMUWithoutEIM("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if intelIOMMUWithoutEIM("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersIOMMUEIM(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"IOMMUEIMOff": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "iommueim", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"IOMMU 没有打开扩展中断", "eim", "on", "不改设备", "data-tip", "intel", "x2APIC"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "iommueim", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "扩展中断已写成 on") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
