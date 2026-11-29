package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingIOMMU(t *testing.T) {
	if !missingIOMMU(`<domain><devices><controller type="usb" model="qemu-xhci"/></devices></domain>`) {
		t.Fatal("a domain without an IOMMU was not marked")
	}
	if !missingIOMMU(`<domain><devices></devices></domain>`) {
		t.Fatal("empty devices were not marked")
	}
	if !missingIOMMU(`<domain></domain>`) {
		t.Fatal("a domain without devices was not marked")
	}
	if missingIOMMU(`<domain><devices><iommu model="intel"/></devices></domain>`) {
		t.Fatal("an intel IOMMU was marked")
	}
	if missingIOMMU(`<domain><devices><iommu model="virtio"/></devices></domain>`) {
		t.Fatal("a virtio IOMMU was marked")
	}
	if missingIOMMU(`<domain><devices><iommu model="smmuv3"/><interface type="bridge"/></devices></domain>`) {
		t.Fatal("an smmuv3 IOMMU was marked")
	}
	if missingIOMMU(`<domain><devices><iommu/></devices></domain>`) {
		t.Fatal("an IOMMU without a model was marked")
	}
	if missingIOMMU("<not") {
		t.Fatal("invalid XML was marked")
	}
	if missingIOMMU("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingIOMMU(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingIOMMU": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "noiommu", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有 IOMMU", "直通", "不添加", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "noiommu", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已有 IOMMU") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
