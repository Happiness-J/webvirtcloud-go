package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestIOMMUsWithoutModel(t *testing.T) {
	if iommusWithoutModel(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without an IOMMU was marked")
	}
	if !iommusWithoutModel(`<domain><devices><iommu></iommu></devices></domain>`) {
		t.Fatal("IOMMU without a model was not marked")
	}
	if !iommusWithoutModel(`<domain><devices><iommu model="other"></iommu></devices></domain>`) {
		t.Fatal("unknown model was not marked")
	}
	for _, model := range []string{"intel", "smmuv3", "virtio", "amd"} {
		if iommusWithoutModel(`<domain><devices><iommu model="` + model + `"></iommu></devices></domain>`) {
			t.Fatalf("%s was marked", model)
		}
	}
	if !iommusWithoutModel(`<domain><devices><iommu model="intel"></iommu><iommu></iommu></devices></domain>`) {
		t.Fatal("one IOMMU without a model was not marked")
	}
	if iommusWithoutModel("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if iommusWithoutModel("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingIOMMUModel(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingIOMMUModel": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingiommumodel", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 IOMMU 型号", "model", "intel", "不改设备", "data-tip", "没有 IOMMU"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingiommumodel", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有 IOMMU") {
		t.Fatal("empty data rendered the missing notice")
	}
}
