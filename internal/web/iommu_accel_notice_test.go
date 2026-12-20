package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestIOMMUsWithoutAccel(t *testing.T) {
	if iommusWithoutAccel(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an iommu was marked")
	}
	if iommusWithoutAccel(`<domain><devices><iommu model="intel"><driver pciBus="0"/></iommu></devices></domain>`) != nil {
		t.Fatal("omitted accel was marked")
	}
	if iommusWithoutAccel(`<domain><devices><iommu model="intel"/></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	for _, value := range []string{"on", "off", "ON", "Off"} {
		if iommusWithoutAccel(`<domain><devices><iommu model="intel"><driver accel="`+value+`"/></iommu></devices></domain>`) != nil {
			t.Fatalf("usable accel %q was marked", value)
		}
	}
	if iommusWithoutAccel(`<domain><devices><iommu model="virtio"><driver accel=" off "/></iommu></devices></domain>`) != nil {
		t.Fatal("trimmed accel was marked")
	}
	blank := iommusWithoutAccel(`<domain><devices><iommu model="virtio"><driver accel=""/></iommu></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio" {
		t.Fatalf("blank accel = %+v", blank)
	}
	padded := iommusWithoutAccel(`<domain><devices><iommu model=" virtio "><driver accel="  "/></iommu></devices></domain>`)
	if len(padded) != 1 || padded[0].Model != "virtio" {
		t.Fatalf("padded accel = %+v", padded)
	}
	other := iommusWithoutAccel(`<domain><devices><iommu model="intel"><driver accel="maybe"/></iommu></devices></domain>`)
	if len(other) != 1 || other[0].Model != "intel" {
		t.Fatalf("other accel = %+v", other)
	}
	unnamed := iommusWithoutAccel(`<domain><devices><iommu><driver accel="yes"/></iommu></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := iommusWithoutAccel(`<domain><devices><iommu model="ok"><driver accel="on" pciBus="2"/></iommu><iommu model="bad"><driver accel="default"/></iommu><iommu model="plain"><driver pciBus="0"/></iommu></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "bad" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if iommusWithoutAccel(`<domain><devices><iommu model="intel"><driver><accel>bad</accel></driver></iommu></devices></domain>`) != nil {
		t.Fatal("nested accel element was marked")
	}
	if iommusWithoutAccel(`<domain><devices><memory model="dimm"><driver accel="bad"/></memory></devices></domain>`) != nil {
		t.Fatal("memory device was marked")
	}
	if iommusWithoutAccel(`<domain><iommu model="intel"><driver accel="bad"/></iommu></domain>`) != nil {
		t.Fatal("iommu outside devices was marked")
	}
	if iommusWithoutAccel("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if iommusWithoutAccel("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingIOMMUAccel(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingIOMMUAccel": []missingIOMMUAccel{{Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingiommuaccel", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 IOMMU 硬件加速", "accel", "不改设备", "data-tip", "没有写明 IOMMU 总线", "virtio", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"default", "maybe", "accel=\"bad\""} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered an accel value via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingiommuaccel", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 IOMMU 已填写 driver accel") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "IOMMU 硬件加速已写成 on 或 off，没有填写 accel，没有 IOMMU，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
