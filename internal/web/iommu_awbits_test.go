package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestIntelIOMMUWithoutAddressWidth(t *testing.T) {
	if !intelIOMMUWithoutAddressWidth(`<domain><devices><iommu model="intel"/></devices></domain>`) {
		t.Fatal("intel iommu without aw_bits was not marked")
	}
	if !intelIOMMUWithoutAddressWidth(`<domain><devices><iommu model="INTEL" aw_bits=""/></devices></domain>`) {
		t.Fatal("uppercase intel iommu with blank aw_bits was not marked")
	}
	if !intelIOMMUWithoutAddressWidth(`<domain><devices><iommu model=" intel " aw_bits="  "/></devices></domain>`) {
		t.Fatal("padded intel iommu with blank aw_bits was not marked")
	}
	if !intelIOMMUWithoutAddressWidth(`<domain><devices><iommu model="intel" caching_mode="on" eim="on"/></devices></domain>`) {
		t.Fatal("intel iommu with only caching mode and eim on was not marked")
	}
	if !intelIOMMUWithoutAddressWidth(`<domain><devices><iommu model="virtio"/><iommu model="intel"/></devices></domain>`) {
		t.Fatal("a second intel iommu without aw_bits was not marked")
	}
	if intelIOMMUWithoutAddressWidth(`<domain><devices><iommu model="intel" aw_bits="48"/></devices></domain>`) {
		t.Fatal("intel iommu with aw_bits filled was marked")
	}
	if intelIOMMUWithoutAddressWidth(`<domain><devices><iommu model="INTEL" aw_bits=" 39 "/></devices></domain>`) {
		t.Fatal("padded aw_bits was marked")
	}
	if intelIOMMUWithoutAddressWidth(`<domain><devices><iommu model="intel" aw_bits="0"/></devices></domain>`) {
		t.Fatal("intel iommu with aw_bits zero was marked")
	}
	if intelIOMMUWithoutAddressWidth(`<domain><devices><iommu model="virtio"/></devices></domain>`) {
		t.Fatal("virtio iommu was marked")
	}
	if intelIOMMUWithoutAddressWidth(`<domain><devices><iommu model="smmuv3" aw_bits=""/></devices></domain>`) {
		t.Fatal("smmuv3 iommu was marked")
	}
	if intelIOMMUWithoutAddressWidth(`<domain><devices><iommu/></devices></domain>`) {
		t.Fatal("iommu without a model was marked")
	}
	if intelIOMMUWithoutAddressWidth(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without an iommu was marked")
	}
	if intelIOMMUWithoutAddressWidth(`<domain></domain>`) {
		t.Fatal("domain without devices was marked")
	}
	if intelIOMMUWithoutAddressWidth("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if intelIOMMUWithoutAddressWidth("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersIOMMUAddressWidth(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"IOMMUAddressWidthBlank": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "iommuawbits", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"IOMMU 没有写明地址宽度", "aw_bits", "不改设备", "data-tip", "intel", "默认值"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "iommuawbits", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "地址宽度已填写") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
