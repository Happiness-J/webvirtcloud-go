package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestCryptosWithoutAlias(t *testing.T) {
	if cryptosWithoutAlias(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a crypto device was marked")
	}
	if cryptosWithoutAlias(`<domain><devices><crypto model="virtio"><address type="pci"></address></crypto></devices></domain>`) != nil {
		t.Fatal("omitted alias was marked")
	}
	for _, value := range []string{"crypto0", "ua-crypto", "crypto.0", "crypto_1"} {
		if cryptosWithoutAlias(`<domain><devices><crypto model="virtio"><alias name="`+value+`"></alias></crypto></devices></domain>`) != nil {
			t.Fatalf("usable alias %q was marked", value)
		}
	}
	blank := cryptosWithoutAlias(`<domain><devices><crypto model="virtio"><alias name=""></alias></crypto></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio" {
		t.Fatalf("blank alias = %+v", blank)
	}
	missingName := cryptosWithoutAlias(`<domain><devices><crypto model="other"><alias></alias></crypto></devices></domain>`)
	if len(missingName) != 1 || missingName[0].Model != "other" {
		t.Fatalf("missing alias name = %+v", missingName)
	}
	padded := cryptosWithoutAlias(`<domain><devices><crypto model="virtio"><alias name=" crypto0 "></alias></crypto></devices></domain>`)
	if len(padded) != 1 || padded[0].Model != "virtio" {
		t.Fatalf("padded alias = %+v", padded)
	}
	spaced := cryptosWithoutAlias(`<domain><devices><crypto model="virtio"><alias name="crypto 0"></alias></crypto></devices></domain>`)
	if len(spaced) != 1 || spaced[0].Model != "virtio" {
		t.Fatalf("spaced alias = %+v", spaced)
	}
	slash := cryptosWithoutAlias(`<domain><devices><crypto model="virtio"><alias name="crypto/0"></alias></crypto></devices></domain>`)
	if len(slash) != 1 || slash[0].Model != "virtio" {
		t.Fatalf("slash alias = %+v", slash)
	}
	unnamed := cryptosWithoutAlias(`<domain><devices><crypto><alias name=""></alias></crypto></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed crypto = %+v", unnamed)
	}
	mixed := cryptosWithoutAlias(`<domain><devices><crypto model="virtio"><alias name="crypto0"></alias></crypto><crypto model="other"><alias name=""></alias></crypto><crypto model="virtio"></crypto></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "other" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if cryptosWithoutAlias(`<domain><devices><crypto model="virtio"><driver iommu="on"></driver></crypto></devices></domain>`) != nil {
		t.Fatal("model or driver was treated as an alias")
	}
	if cryptosWithoutAlias(`<domain><devices><crypto model="virtio"><backend><alias name=""></alias></backend></crypto></devices></domain>`) != nil {
		t.Fatal("nested alias was treated as the crypto alias")
	}
	if cryptosWithoutAlias(`<domain><devices><rng model="virtio"><alias name=""></alias></rng></devices></domain>`) != nil {
		t.Fatal("rng was marked as a crypto device")
	}
	if cryptosWithoutAlias(`<domain><crypto model="virtio"><alias name=""></alias></crypto></domain>`) != nil {
		t.Fatal("crypto outside devices was marked")
	}
	if cryptosWithoutAlias("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if cryptosWithoutAlias("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingCryptoAlias(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingCryptoAliases": []missingCryptoAlias{{Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcryptoalias", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明加密设备别名", "alias", "不改设备", "data-tip", "没有写明加密设备型号", "virtio", "未写型号", "不显示别名"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"ua-secret", "crypto/0", "name=\""} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered an alias via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcryptoalias", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些加密设备已填写 alias") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "加密设备别名已由字母、数字、下划线、连字符或点组成，没有填写 alias，没有加密设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
