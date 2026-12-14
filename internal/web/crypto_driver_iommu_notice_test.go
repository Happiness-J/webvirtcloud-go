package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestCryptosWithoutDriverIOMMU(t *testing.T) {
	if cryptosWithoutDriverIOMMU(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a crypto device was marked")
	}
	if cryptosWithoutDriverIOMMU(`<domain><devices><crypto model="virtio"></crypto></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	if cryptosWithoutDriverIOMMU(`<domain><devices><crypto model="virtio"><driver></driver></crypto></devices></domain>`) != nil {
		t.Fatal("omitted iommu was marked")
	}
	for _, value := range []string{"on", "off", "ON", "Off"} {
		if cryptosWithoutDriverIOMMU(`<domain><devices><crypto model="virtio"><driver iommu="`+value+`"></driver></crypto></devices></domain>`) != nil {
			t.Fatalf("usable iommu %q was marked", value)
		}
	}
	blank := cryptosWithoutDriverIOMMU(`<domain><devices><crypto model="virtio"><driver iommu=""></driver></crypto></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio" {
		t.Fatalf("blank iommu = %+v", blank)
	}
	if cryptosWithoutDriverIOMMU(`<domain><devices><crypto model="virtio"><driver iommu=" off "></driver></crypto></devices></domain>`) != nil {
		t.Fatal("trimmed iommu was marked")
	}
	spaces := cryptosWithoutDriverIOMMU(`<domain><devices><crypto model="virtio"><driver iommu="  "></driver></crypto></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "virtio" {
		t.Fatalf("space-only iommu = %+v", spaces)
	}
	maybe := cryptosWithoutDriverIOMMU(`<domain><devices><crypto model="virtio"><driver iommu="maybe"></driver></crypto></devices></domain>`)
	if len(maybe) != 1 || maybe[0].Model != "virtio" {
		t.Fatalf("unknown iommu = %+v", maybe)
	}
	mixed := cryptosWithoutDriverIOMMU(`<domain><devices><crypto model="virtio"><driver iommu="on"></driver></crypto><crypto model="other"><driver iommu=""></driver></crypto><crypto model="virtio"><driver></driver></crypto></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "other" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if cryptosWithoutDriverIOMMU(`<domain><devices><crypto model="other"><driver packed="maybe"></driver></crypto></devices></domain>`) != nil {
		t.Fatal("model or packed was treated as iommu")
	}
	if cryptosWithoutDriverIOMMU(`<domain><devices><crypto model="virtio"><backend><driver iommu=""></driver></backend></crypto></devices></domain>`) != nil {
		t.Fatal("nested iommu was treated as the device iommu")
	}
	if cryptosWithoutDriverIOMMU(`<domain><devices><input type="mouse"><driver iommu=""></driver></input></devices></domain>`) != nil {
		t.Fatal("input was marked as a crypto device")
	}
	unnamed := cryptosWithoutDriverIOMMU(`<domain><devices><crypto><driver iommu=""></driver></crypto></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed crypto = %+v", unnamed)
	}
	if cryptosWithoutDriverIOMMU("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if cryptosWithoutDriverIOMMU("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingCryptoDriverIOMMU(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingCryptoDriverIOMMUs": []missingCryptoDriverIOMMU{{Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcryptodriveriommu", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明加密设备驱动 IOMMU", "driver iommu", "不改设备", "data-tip", "没有写明加密设备型号", "virtio", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcryptodriveriommu", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些加密设备已填写 driver iommu") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "加密设备驱动 IOMMU 已写成 on 或 off，没有填写 iommu，没有加密设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
