package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestCryptosWithoutBackendModel(t *testing.T) {
	if cryptosWithoutBackendModel(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a crypto device was marked")
	}
	if cryptosWithoutBackendModel(`<domain><devices><crypto model="virtio" type="qemu"></crypto></devices></domain>`) != nil {
		t.Fatal("omitted backend was marked")
	}
	if cryptosWithoutBackendModel(`<domain><devices><crypto model="virtio" type="qemu"><backend></backend></crypto></devices></domain>`) != nil {
		t.Fatal("omitted backend model was marked")
	}
	for _, value := range []string{"builtin", "lkcf", "BUILTIN", " Lkcf "} {
		if cryptosWithoutBackendModel(`<domain><devices><crypto model="virtio"><backend model="`+value+`"></backend></crypto></devices></domain>`) != nil {
			t.Fatalf("usable backend model %q was marked", value)
		}
	}
	blank := cryptosWithoutBackendModel(`<domain><devices><crypto model="virtio"><backend model=""></backend></crypto></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio" {
		t.Fatalf("blank backend model = %+v", blank)
	}
	spaces := cryptosWithoutBackendModel(`<domain><devices><crypto model="other"><backend model="  "></backend></crypto></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "other" {
		t.Fatalf("spaced backend model = %+v", spaces)
	}
	unknown := cryptosWithoutBackendModel(`<domain><devices><crypto model="virtio"><backend model="random"></backend></crypto></devices></domain>`)
	if len(unknown) != 1 || unknown[0].Model != "virtio" {
		t.Fatalf("unknown backend model = %+v", unknown)
	}
	unnamed := cryptosWithoutBackendModel(`<domain><devices><crypto><backend model="qemu"></backend></crypto></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed crypto = %+v", unnamed)
	}
	mixed := cryptosWithoutBackendModel(`<domain><devices><crypto model="virtio"><backend model="builtin"></backend></crypto><crypto model="other"><backend model="other"></backend></crypto><crypto model="virtio"></crypto></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "other" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if cryptosWithoutBackendModel(`<domain><devices><crypto model="virtio"><driver iommu="on"></driver></crypto></devices></domain>`) != nil {
		t.Fatal("device model or driver was treated as a backend model")
	}
	if cryptosWithoutBackendModel(`<domain><devices><crypto model="virtio"><backend><source model="bad"></source></backend></crypto></devices></domain>`) != nil {
		t.Fatal("nested model was treated as the backend model")
	}
	if cryptosWithoutBackendModel(`<domain><devices><rng model="virtio"><backend model="bad"></backend></rng></devices></domain>`) != nil {
		t.Fatal("rng was marked as a crypto device")
	}
	if cryptosWithoutBackendModel(`<domain><crypto model="virtio"><backend model=""></backend></crypto></domain>`) != nil {
		t.Fatal("crypto outside devices was marked")
	}
	if cryptosWithoutBackendModel("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if cryptosWithoutBackendModel("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingCryptoBackendModel(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingCryptoBackendModels": []missingCryptoBackendModel{{Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcryptobackendmodel", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明加密设备后端型号", "virtio", "未写型号", "builtin", "lkcf", "不改设备", "data-tip", "没有写明加密设备型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcryptobackendmodel", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些加密设备已填写 backend model") {
		t.Fatal("empty data rendered the missing notice")
	}
}
