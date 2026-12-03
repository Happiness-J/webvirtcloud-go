package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRNGsWithoutRate(t *testing.T) {
	if rngsWithoutRate(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without an RNG was marked")
	}
	if !rngsWithoutRate(`<domain><devices><rng model="virtio"><backend model="random"/></rng></devices></domain>`) {
		t.Fatal("backend without a rate was not marked")
	}
	if !rngsWithoutRate(`<domain><devices><rng model="virtio"><rate bytes="1024"/></rng></devices></domain>`) {
		t.Fatal("bytes without period was not marked")
	}
	if !rngsWithoutRate(`<domain><devices><rng model="virtio"><rate period="1000"/></rng></devices></domain>`) {
		t.Fatal("period without bytes was not marked")
	}
	if !rngsWithoutRate(`<domain><devices><rng model="virtio"><rate bytes="  " period="1000"/></rng></devices></domain>`) {
		t.Fatal("blank bytes was not marked")
	}
	if !rngsWithoutRate(`<domain><devices><rng model="virtio"><rate bytes="1024" period="1000"/></rng><rng model="virtio"><backend model="random"/></rng></devices></domain>`) {
		t.Fatal("one of two RNGs without a rate was not marked")
	}
	if rngsWithoutRate(`<domain><devices><rng model="virtio"><backend model="random"/><rate bytes="1024" period="1000"/></rng></devices></domain>`) {
		t.Fatal("rate beside a backend was marked")
	}
	if rngsWithoutRate("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if rngsWithoutRate("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingRNGRate(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRNGRate": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingrngrate", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明随机数速率", "rate", "period", "bytes", "不改设备", "data-tip", "随机数设备没有写明后端", "没有随机数设备"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingrngrate", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有随机数设备") {
		t.Fatal("empty data rendered the missing notice")
	}
}
