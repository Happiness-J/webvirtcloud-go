package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestIOMMUsWithoutGranule(t *testing.T) {
	if iommusWithoutGranule(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an iommu was marked")
	}
	if iommusWithoutGranule(`<domain><devices><iommu model="intel"><driver accel="on"/></iommu></devices></domain>`) != nil {
		t.Fatal("omitted granule was marked")
	}
	if iommusWithoutGranule(`<domain><devices><iommu model="intel"/></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	usable := `<domain><devices><iommu model="virtio"><driver><granule mode="host" size="4" unit="KiB"/></driver></iommu></devices></domain>`
	if iommusWithoutGranule(usable) != nil {
		t.Fatal("usable granule was marked")
	}
	for _, xmlText := range []string{
		`<domain><devices><iommu model="virtio"><driver><granule mode=" HOST " size=" 4 " unit=" KiB "/></driver></iommu></devices></domain>`,
		`<domain><devices><iommu model="virtio"><driver><granule mode="host" size="1" unit="b"/></driver></iommu></devices></domain>`,
		`<domain><devices><iommu model="virtio"><driver><granule mode="host" size="2" unit="EIB"/></driver></iommu></devices></domain>`,
	} {
		if iommusWithoutGranule(xmlText) != nil {
			t.Fatalf("usable granule was marked: %s", xmlText)
		}
	}
	cases := []struct {
		name string
		xml  string
	}{
		{"other mode", `<domain><devices><iommu model="intel"><driver><granule mode="guest" size="4" unit="KiB"/></driver></iommu></devices></domain>`},
		{"blank mode", `<domain><devices><iommu model="intel"><driver><granule mode="" size="4" unit="KiB"/></driver></iommu></devices></domain>`},
		{"omitted mode", `<domain><devices><iommu model="intel"><driver><granule size="4" unit="KiB"/></driver></iommu></devices></domain>`},
		{"blank size", `<domain><devices><iommu model="intel"><driver><granule mode="host" size="" unit="KiB"/></driver></iommu></devices></domain>`},
		{"zero size", `<domain><devices><iommu model="intel"><driver><granule mode="host" size="0" unit="KiB"/></driver></iommu></devices></domain>`},
		{"negative size", `<domain><devices><iommu model="intel"><driver><granule mode="host" size="-1" unit="KiB"/></driver></iommu></devices></domain>`},
		{"fraction size", `<domain><devices><iommu model="intel"><driver><granule mode="host" size="4.5" unit="KiB"/></driver></iommu></devices></domain>`},
		{"omitted size", `<domain><devices><iommu model="intel"><driver><granule mode="host" unit="KiB"/></driver></iommu></devices></domain>`},
		{"blank unit", `<domain><devices><iommu model="intel"><driver><granule mode="host" size="4" unit=""/></driver></iommu></devices></domain>`},
		{"unknown unit", `<domain><devices><iommu model="intel"><driver><granule mode="host" size="4" unit="pages"/></driver></iommu></devices></domain>`},
		{"omitted unit", `<domain><devices><iommu model="intel"><driver><granule mode="host" size="4"/></driver></iommu></devices></domain>`},
		{"empty granule", `<domain><devices><iommu model="intel"><driver><granule/></driver></iommu></devices></domain>`},
	}
	for _, tc := range cases {
		got := iommusWithoutGranule(tc.xml)
		if len(got) != 1 || got[0].Model != "intel" {
			t.Fatalf("%s = %+v", tc.name, got)
		}
	}
	unnamed := iommusWithoutGranule(`<domain><devices><iommu><driver><granule mode="guest" size="4" unit="KiB"/></driver></iommu></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	padded := iommusWithoutGranule(`<domain><devices><iommu model=" virtio "><driver><granule mode="other" size="4" unit="KiB"/></driver></iommu></devices></domain>`)
	if len(padded) != 1 || padded[0].Model != "virtio" {
		t.Fatalf("padded model = %+v", padded)
	}
	mixed := iommusWithoutGranule(`<domain><devices><iommu model="ok"><driver accel="off"><granule mode="host" size="4" unit="KiB"/></driver></iommu><iommu model="bad"><driver><granule mode="host" size="0" unit="KiB"/></driver></iommu><iommu model="plain"><driver accel="on"/></iommu></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "bad" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if iommusWithoutGranule(`<domain><devices><iommu model="intel"><driver><cache><granule mode="guest" size="4" unit="KiB"/></cache></driver></iommu></devices></domain>`) != nil {
		t.Fatal("nested granule element was marked")
	}
	if iommusWithoutGranule(`<domain><devices><memory model="dimm"><driver><granule mode="guest" size="4" unit="KiB"/></driver></memory></devices></domain>`) != nil {
		t.Fatal("memory device was marked")
	}
	if iommusWithoutGranule(`<domain><iommu model="intel"><driver><granule mode="guest" size="4" unit="KiB"/></driver></iommu></domain>`) != nil {
		t.Fatal("iommu outside devices was marked")
	}
	if iommusWithoutGranule("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if iommusWithoutGranule("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingIOMMUGranule(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingIOMMUGranule": []missingIOMMUGranule{{Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingiommugranule", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 IOMMU 页粒度", "granule", "host", "正整数", "不改设备", "data-tip", "没有写明 IOMMU 硬件加速", "virtio", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"pages", "mode=\"bad\""} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a granule value via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingiommugranule", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 IOMMU 已填写 driver granule") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "IOMMU 页粒度已写成 host、正整数和已知容量单位，没有填写 granule，没有 IOMMU，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
