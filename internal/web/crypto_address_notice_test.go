package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestCryptosWithoutAddress(t *testing.T) {
	if cryptosWithoutAddress(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a crypto device was marked")
	}
	missing := cryptosWithoutAddress(`<domain><devices><crypto model="virtio"></crypto></devices></domain>`)
	if len(missing) != 1 || missing[0].Model != "virtio" {
		t.Fatal("crypto without an address type was not marked")
	}
	blank := cryptosWithoutAddress(`<domain><devices><crypto model="virtio"><address type="  "></address></crypto></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio" {
		t.Fatal("blank address type was not marked")
	}
	unnamed := cryptosWithoutAddress(`<domain><devices><crypto></crypto></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatal("crypto without a model or address was not marked")
	}
	if cryptosWithoutAddress(`<domain><devices><crypto model="virtio"><address type="pci"></address></crypto></devices></domain>`) != nil {
		t.Fatal("crypto with an address type was marked")
	}
	mixed := cryptosWithoutAddress(`<domain><devices><crypto model="virtio"><address type="pci"></address></crypto><crypto model="other"></crypto></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "other" {
		t.Fatal("one unset address among addressed devices was not marked")
	}
	if cryptosWithoutAddress(`<domain><devices><rng model="virtio"></rng></devices></domain>`) != nil {
		t.Fatal("rng device was marked as a crypto device")
	}
	if cryptosWithoutAddress("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if cryptosWithoutAddress("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingCryptoAddress(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingCryptoAddresses": []missingCryptoAddress{{Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcryptoaddress", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明加密设备地址", "address type", "不改设备", "data-tip", "没有写明加密设备型号", "virtio", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcryptoaddress", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些加密设备没有填写 address type") {
		t.Fatal("empty data rendered the missing notice")
	}
}
