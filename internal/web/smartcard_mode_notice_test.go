package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestSmartcardsWithoutMode(t *testing.T) {
	if smartcardsWithoutMode(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a smartcard was marked")
	}
	if !smartcardsWithoutMode(`<domain><devices><smartcard></smartcard></devices></domain>`) {
		t.Fatal("smartcard without a mode was not marked")
	}
	if !smartcardsWithoutMode(`<domain><devices><smartcard mode="other"></smartcard></devices></domain>`) {
		t.Fatal("unknown mode was not marked")
	}
	for _, mode := range []string{"host", "host-certificates", "passthrough"} {
		if smartcardsWithoutMode(`<domain><devices><smartcard mode="` + mode + `"></smartcard></devices></domain>`) {
			t.Fatalf("%s was marked", mode)
		}
	}
	if !smartcardsWithoutMode(`<domain><devices><rng model="virtio"></rng><smartcard></smartcard></devices></domain>`) {
		t.Fatal("RNG beside an untyped smartcard was not marked")
	}
	if smartcardsWithoutMode(`<domain><devices><rng model="virtio"></rng></devices></domain>`) {
		t.Fatal("RNG without a smartcard was marked")
	}
	if smartcardsWithoutMode("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if smartcardsWithoutMode("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingSmartcardMode(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingSmartcardMode": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsmartcardmode", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明智能卡模式", "mode", "passthrough", "不改设备", "data-tip", "没有写明随机数设备型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsmartcardmode", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有智能卡") {
		t.Fatal("empty data rendered the missing notice")
	}
}
