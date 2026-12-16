package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestCryptosWithoutBackendQueues(t *testing.T) {
	if cryptosWithoutBackendQueues(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a crypto device was marked")
	}
	if cryptosWithoutBackendQueues(`<domain><devices><crypto model="virtio"><backend model="builtin"></backend></crypto></devices></domain>`) != nil {
		t.Fatal("omitted queues was marked")
	}
	for _, value := range []string{"1", "16", " 2 "} {
		if cryptosWithoutBackendQueues(`<domain><devices><crypto model="virtio"><backend model="lkcf" queues="`+value+`"></backend></crypto></devices></domain>`) != nil {
			t.Fatalf("positive queues %q was marked", value)
		}
	}
	for _, model := range []string{"builtin", "BUILTIN", " Lkcf "} {
		if cryptosWithoutBackendQueues(`<domain><devices><crypto model="virtio"><backend model="`+model+`" queues="1"></backend></crypto></devices></domain>`) != nil {
			t.Fatalf("usable backend model %q was marked", model)
		}
	}
	blank := cryptosWithoutBackendQueues(`<domain><devices><crypto model="virtio"><backend model="builtin" queues=""></backend></crypto></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio" {
		t.Fatalf("blank queues = %+v", blank)
	}
	spaces := cryptosWithoutBackendQueues(`<domain><devices><crypto model="other"><backend model="lkcf" queues="  "></backend></crypto></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Model != "other" {
		t.Fatalf("spaced queues = %+v", spaces)
	}
	zero := cryptosWithoutBackendQueues(`<domain><devices><crypto model="virtio"><backend model="builtin" queues="0"></backend></crypto></devices></domain>`)
	if len(zero) != 1 || zero[0].Model != "virtio" {
		t.Fatalf("zero queues = %+v", zero)
	}
	signed := cryptosWithoutBackendQueues(`<domain><devices><crypto model="virtio"><backend model="lkcf" queues="-1"></backend></crypto></devices></domain>`)
	if len(signed) != 1 || signed[0].Model != "virtio" {
		t.Fatalf("signed queues = %+v", signed)
	}
	fraction := cryptosWithoutBackendQueues(`<domain><devices><crypto model="virtio"><backend model="builtin" queues="1.5"></backend></crypto></devices></domain>`)
	if len(fraction) != 1 || fraction[0].Model != "virtio" {
		t.Fatalf("fractional queues = %+v", fraction)
	}
	unnamed := cryptosWithoutBackendQueues(`<domain><devices><crypto><backend model="builtin" queues="none"></backend></crypto></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed crypto = %+v", unnamed)
	}
	mixed := cryptosWithoutBackendQueues(`<domain><devices><crypto model="virtio"><backend model="builtin" queues="2"></backend></crypto><crypto model="other"><backend model="lkcf" queues=""></backend></crypto><crypto model="virtio"><backend model="builtin"></backend></crypto></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "other" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if cryptosWithoutBackendQueues(`<domain><devices><crypto model="virtio"><backend model="random" queues=""></backend></crypto></devices></domain>`) != nil {
		t.Fatal("unusable backend model was marked")
	}
	if cryptosWithoutBackendQueues(`<domain><devices><crypto model="virtio"><backend queues="0"></backend></crypto></devices></domain>`) != nil {
		t.Fatal("omitted backend model was marked")
	}
	if cryptosWithoutBackendQueues(`<domain><devices><crypto model="virtio"><driver queues="0"></driver></crypto></devices></domain>`) != nil {
		t.Fatal("driver queues were treated as backend queues")
	}
	if cryptosWithoutBackendQueues(`<domain><devices><crypto model="virtio"><backend model="builtin"><source queues="0"></source></backend></crypto></devices></domain>`) != nil {
		t.Fatal("nested queues were treated as backend queues")
	}
	if cryptosWithoutBackendQueues(`<domain><devices><rng model="virtio"><backend model="builtin" queues=""></backend></rng></devices></domain>`) != nil {
		t.Fatal("rng was marked as a crypto device")
	}
	if cryptosWithoutBackendQueues(`<domain><crypto model="virtio"><backend model="builtin" queues=""></backend></crypto></domain>`) != nil {
		t.Fatal("crypto outside devices was marked")
	}
	if cryptosWithoutBackendQueues("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if cryptosWithoutBackendQueues("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingCryptoBackendQueues(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingCryptoBackendQueues": []missingCryptoBackendQueues{{Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcryptobackendqueues", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明加密设备后端队列", "virtio", "未写型号", "queues", "正整数", "不改设备", "data-tip", "没有写明加密设备后端型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcryptobackendqueues", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些加密设备的 backend model") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "加密设备后端队列已写成正整数") {
		t.Fatal("empty state did not explain a usable queue count")
	}
}
