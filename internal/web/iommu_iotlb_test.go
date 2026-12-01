package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestIntelIOMMUWithoutIOTLB(t *testing.T) {
	if !intelIOMMUWithoutIOTLB(`<domain><devices><iommu model="intel"/></devices></domain>`) {
		t.Fatal("intel iommu without iotlb was not marked")
	}
	if !intelIOMMUWithoutIOTLB(`<domain><devices><iommu model="INTEL" iotlb=""/></devices></domain>`) {
		t.Fatal("uppercase intel iommu with blank iotlb was not marked")
	}
	if !intelIOMMUWithoutIOTLB(`<domain><devices><iommu model=" intel " iotlb="  "/></devices></domain>`) {
		t.Fatal("padded intel iommu with blank iotlb was not marked")
	}
	if !intelIOMMUWithoutIOTLB(`<domain><devices><iommu model="intel" iotlb="off"/></devices></domain>`) {
		t.Fatal("intel iommu with iotlb off was not marked")
	}
	if !intelIOMMUWithoutIOTLB(`<domain><devices><iommu model="intel" iotlb="maybe"/></devices></domain>`) {
		t.Fatal("intel iommu with other iotlb was not marked")
	}
	if !intelIOMMUWithoutIOTLB(`<domain><devices><iommu model="intel" intremap="on" caching_mode="on"/></devices></domain>`) {
		t.Fatal("intel iommu with only intremap and caching_mode on was not marked")
	}
	if !intelIOMMUWithoutIOTLB(`<domain><devices><iommu model="virtio"/><iommu model="intel"/></devices></domain>`) {
		t.Fatal("a second intel iommu without iotlb was not marked")
	}
	if intelIOMMUWithoutIOTLB(`<domain><devices><iommu model="intel" iotlb="on"/></devices></domain>`) {
		t.Fatal("intel iommu with iotlb on was marked")
	}
	if intelIOMMUWithoutIOTLB(`<domain><devices><iommu model="INTEL" iotlb=" ON "/></devices></domain>`) {
		t.Fatal("padded iotlb on was marked")
	}
	if intelIOMMUWithoutIOTLB(`<domain><devices><iommu model="virtio"/></devices></domain>`) {
		t.Fatal("virtio iommu was marked")
	}
	if intelIOMMUWithoutIOTLB(`<domain><devices><iommu model="smmuv3" iotlb="off"/></devices></domain>`) {
		t.Fatal("smmuv3 iommu was marked")
	}
	if intelIOMMUWithoutIOTLB(`<domain><devices><iommu/></devices></domain>`) {
		t.Fatal("iommu without a model was marked")
	}
	if intelIOMMUWithoutIOTLB(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without an iommu was marked")
	}
	if intelIOMMUWithoutIOTLB(`<domain></domain>`) {
		t.Fatal("domain without devices was marked")
	}
	if intelIOMMUWithoutIOTLB("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if intelIOMMUWithoutIOTLB("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersIOMMUIOTLB(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"IOMMUIOTLBOff": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "iommuiotlb", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"IOMMU 没有打开设备 IOTLB", "iotlb", "on", "不改设备", "data-tip", "intel", "地址翻译"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "iommuiotlb", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "设备 IOTLB 已写成 on") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
