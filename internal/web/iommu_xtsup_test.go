package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestIntelIOMMUWithoutXTSUP(t *testing.T) {
	if !intelIOMMUWithoutXTSUP(`<domain><devices><iommu model="intel"/></devices></domain>`) {
		t.Fatal("intel iommu without xtsup was not marked")
	}
	if !intelIOMMUWithoutXTSUP(`<domain><devices><iommu model="INTEL" xtsup=""/></devices></domain>`) {
		t.Fatal("uppercase intel iommu with blank xtsup was not marked")
	}
	if !intelIOMMUWithoutXTSUP(`<domain><devices><iommu model=" intel " xtsup="  "/></devices></domain>`) {
		t.Fatal("padded intel iommu with blank xtsup was not marked")
	}
	if !intelIOMMUWithoutXTSUP(`<domain><devices><iommu model="intel" xtsup="off"/></devices></domain>`) {
		t.Fatal("intel iommu with xtsup off was not marked")
	}
	if !intelIOMMUWithoutXTSUP(`<domain><devices><iommu model="intel" xtsup="maybe"/></devices></domain>`) {
		t.Fatal("intel iommu with other xtsup was not marked")
	}
	if !intelIOMMUWithoutXTSUP(`<domain><devices><iommu model="intel" aw_bits="48" iotlb="on"/></devices></domain>`) {
		t.Fatal("intel iommu with only address width and iotlb was not marked")
	}
	if !intelIOMMUWithoutXTSUP(`<domain><devices><iommu model="virtio"/><iommu model="intel"/></devices></domain>`) {
		t.Fatal("a second intel iommu without xtsup was not marked")
	}
	if intelIOMMUWithoutXTSUP(`<domain><devices><iommu model="intel" xtsup="on"/></devices></domain>`) {
		t.Fatal("intel iommu with xtsup on was marked")
	}
	if intelIOMMUWithoutXTSUP(`<domain><devices><iommu model="INTEL" xtsup=" ON "/></devices></domain>`) {
		t.Fatal("padded xtsup on was marked")
	}
	if intelIOMMUWithoutXTSUP(`<domain><devices><iommu model="virtio"/></devices></domain>`) {
		t.Fatal("virtio iommu was marked")
	}
	if intelIOMMUWithoutXTSUP(`<domain><devices><iommu model="smmuv3" xtsup="off"/></devices></domain>`) {
		t.Fatal("smmuv3 iommu was marked")
	}
	if intelIOMMUWithoutXTSUP(`<domain><devices><iommu/></devices></domain>`) {
		t.Fatal("iommu without a model was marked")
	}
	if intelIOMMUWithoutXTSUP(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without an iommu was marked")
	}
	if intelIOMMUWithoutXTSUP(`<domain></domain>`) {
		t.Fatal("domain without devices was marked")
	}
	if intelIOMMUWithoutXTSUP("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if intelIOMMUWithoutXTSUP("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersIOMMUXTSUP(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"IOMMUXTSUPOff": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "iommuxstup", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"IOMMU 没有打开扩展页表", "xtsup", "不改设备", "data-tip", "intel", "扩展页表"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "iommuxstup", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "扩展页表已写成 on") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
