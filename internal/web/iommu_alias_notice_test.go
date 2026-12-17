package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestIOMMUsWithoutAlias(t *testing.T) {
	if iommusWithoutAlias(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an IOMMU was marked")
	}
	if iommusWithoutAlias(`<domain><devices><iommu model="intel"><driver aw_bits="48"></driver></iommu></devices></domain>`) != nil {
		t.Fatal("omitted alias was marked")
	}
	for _, value := range []string{"iommu0", "ua-iommu", "iommu.0", "iommu_1"} {
		if iommusWithoutAlias(`<domain><devices><iommu model="intel"><alias name="`+value+`"></alias></iommu></devices></domain>`) != nil {
			t.Fatalf("usable alias %q was marked", value)
		}
	}
	blank := iommusWithoutAlias(`<domain><devices><iommu model="intel"><alias name=""></alias></iommu></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "intel" {
		t.Fatalf("blank alias = %+v", blank)
	}
	missingName := iommusWithoutAlias(`<domain><devices><iommu model="virtio"><alias></alias></iommu></devices></domain>`)
	if len(missingName) != 1 || missingName[0].Model != "virtio" {
		t.Fatalf("missing alias name = %+v", missingName)
	}
	padded := iommusWithoutAlias(`<domain><devices><iommu model="intel"><alias name=" iommu0 "></alias></iommu></devices></domain>`)
	if len(padded) != 1 || padded[0].Model != "intel" {
		t.Fatalf("padded alias = %+v", padded)
	}
	spaced := iommusWithoutAlias(`<domain><devices><iommu model="intel"><alias name="iommu 0"></alias></iommu></devices></domain>`)
	if len(spaced) != 1 || spaced[0].Model != "intel" {
		t.Fatalf("spaced alias = %+v", spaced)
	}
	slash := iommusWithoutAlias(`<domain><devices><iommu model="intel"><alias name="iommu/0"></alias></iommu></devices></domain>`)
	if len(slash) != 1 || slash[0].Model != "intel" {
		t.Fatalf("slash alias = %+v", slash)
	}
	unnamed := iommusWithoutAlias(`<domain><devices><iommu><alias name=""></alias></iommu></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed IOMMU = %+v", unnamed)
	}
	mixed := iommusWithoutAlias(`<domain><devices><iommu model="intel"><alias name="iommu0"></alias></iommu><iommu model="virtio"><alias name=""></alias></iommu><iommu model="amd"></iommu></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "virtio" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if iommusWithoutAlias(`<domain><devices><iommu model="intel"><driver iommu="on"></driver></iommu></devices></domain>`) != nil {
		t.Fatal("model or driver was treated as an alias")
	}
	if iommusWithoutAlias(`<domain><devices><iommu model="intel"><driver><alias name=""></alias></driver></iommu></devices></domain>`) != nil {
		t.Fatal("nested alias was treated as the IOMMU alias")
	}
	if iommusWithoutAlias(`<domain><devices><rng model="virtio"><alias name=""></alias></rng></devices></domain>`) != nil {
		t.Fatal("rng was marked as an IOMMU")
	}
	if iommusWithoutAlias(`<domain><iommu model="intel"><alias name=""></alias></iommu></domain>`) != nil {
		t.Fatal("IOMMU outside devices was marked")
	}
	if iommusWithoutAlias("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if iommusWithoutAlias("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingIOMMUAlias(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingIOMMUAliases": []missingIOMMUAlias{{Model: "intel"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingiommualias", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 IOMMU 别名", "alias", "不改设备", "data-tip", "没有写明 IOMMU 型号", "intel", "未写型号", "不显示别名"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"ua-secret", "iommu/0", "name=\""} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered an alias via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingiommualias", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 IOMMU 已填写 alias") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "IOMMU 别名已由字母、数字、下划线、连字符或点组成，没有填写 alias，没有 IOMMU，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
