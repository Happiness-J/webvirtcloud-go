package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestCryptosWithoutModel(t *testing.T) {
	if cryptosWithoutModel(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a crypto device was marked")
	}
	if !cryptosWithoutModel(`<domain><devices><crypto type="qemu"><backend model="builtin"/></crypto></devices></domain>`) {
		t.Fatal("crypto device without a model was not marked")
	}
	if !cryptosWithoutModel(`<domain><devices><crypto model="  " type="qemu"></crypto></devices></domain>`) {
		t.Fatal("blank model was not marked")
	}
	if !cryptosWithoutModel(`<domain><devices><crypto model="other" type="qemu"></crypto></devices></domain>`) {
		t.Fatal("unknown model was not marked")
	}
	if cryptosWithoutModel(`<domain><devices><crypto model="virtio" type="qemu"><backend model="builtin"/></crypto></devices></domain>`) {
		t.Fatal("virtio model was marked")
	}
	if !cryptosWithoutModel(`<domain><devices><crypto model="virtio" type="qemu"></crypto><crypto type="qemu"></crypto></devices></domain>`) {
		t.Fatal("one unset model among known models was not marked")
	}
	if cryptosWithoutModel(`<domain><devices><rng model="virtio"><backend model="random"/></rng></devices></domain>`) {
		t.Fatal("RNG without a crypto device was marked")
	}
	if cryptosWithoutModel("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if cryptosWithoutModel("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingCryptoModel(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingCryptoModel": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcryptomodel", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明加密设备型号", "model", "virtio", "不改设备", "data-tip", "没有写明随机数设备型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcryptomodel", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有加密设备") {
		t.Fatal("empty data rendered the missing notice")
	}
}
