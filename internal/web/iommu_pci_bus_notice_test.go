package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestIOMMUsWithoutPciBus(t *testing.T) {
	if iommusWithoutPciBus(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an iommu was marked")
	}
	if iommusWithoutPciBus(`<domain><devices><iommu model="intel"><driver aw_bits="48"/></iommu></devices></domain>`) != nil {
		t.Fatal("omitted driver pciBus was marked")
	}
	if iommusWithoutPciBus(`<domain><devices><iommu model="intel"/></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	for _, value := range []string{"0", "1", "255", " 32 "} {
		if iommusWithoutPciBus(`<domain><devices><iommu model="intel"><driver pciBus="`+value+`"/></iommu></devices></domain>`) != nil {
			t.Fatalf("usable pciBus %q was marked", value)
		}
	}
	blank := iommusWithoutPciBus(`<domain><devices><iommu model="virtio"><driver pciBus=""/></iommu></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio" {
		t.Fatalf("blank pciBus = %+v", blank)
	}
	padded := iommusWithoutPciBus(`<domain><devices><iommu model=" virtio "><driver pciBus="  "/></iommu></devices></domain>`)
	if len(padded) != 1 || padded[0].Model != "virtio" {
		t.Fatalf("padded pciBus = %+v", padded)
	}
	other := iommusWithoutPciBus(`<domain><devices><iommu model="intel"><driver pciBus="bus"/></iommu></devices></domain>`)
	if len(other) != 1 || other[0].Model != "intel" {
		t.Fatalf("non integer pciBus = %+v", other)
	}
	negative := iommusWithoutPciBus(`<domain><devices><iommu model="smmuv3"><driver pciBus="-1"/></iommu></devices></domain>`)
	if len(negative) != 1 || negative[0].Model != "smmuv3" {
		t.Fatalf("negative pciBus = %+v", negative)
	}
	unnamed := iommusWithoutPciBus(`<domain><devices><iommu><driver pciBus="1.5"/></iommu></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := iommusWithoutPciBus(`<domain><devices><iommu model="ok"><driver pciBus="2" aw_bits="48"/></iommu><iommu model="bad"><driver pciBus="default"/></iommu><iommu model="plain"><driver aw_bits="39"/></iommu></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "bad" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if iommusWithoutPciBus(`<domain><devices><iommu model="intel"><driver aw_bits="48"/></iommu></devices></domain>`) != nil {
		t.Fatal("address width was treated as a bus")
	}
	if iommusWithoutPciBus(`<domain><devices><iommu model="intel"><driver><pciBus>bad</pciBus></driver></iommu></devices></domain>`) != nil {
		t.Fatal("nested pciBus element was marked")
	}
	if iommusWithoutPciBus(`<domain><devices><memory model="dimm"><driver pciBus="bad"/></memory></devices></domain>`) != nil {
		t.Fatal("another device was marked as an iommu")
	}
	if iommusWithoutPciBus(`<domain><iommu model="intel"><driver pciBus="bad"/></iommu></domain>`) != nil {
		t.Fatal("iommu outside devices was marked")
	}
	if iommusWithoutPciBus("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if iommusWithoutPciBus("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingIOMMUPciBus(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingIOMMUPciBus": []missingIOMMUPciBus{{Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingiommupcibus", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 IOMMU 总线", "pciBus", "不改设备", "data-tip", "IOMMU 没有写明地址宽度", "virtio", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"default", "bus", "pciBus=\"bad\""} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a pciBus value via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingiommupcibus", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 IOMMU 已填写 driver pciBus") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "IOMMU 总线已是非负整数，没有填写 pciBus，没有 IOMMU，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
