package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRNGsWithoutRateBytes(t *testing.T) {
	if rngsWithoutRateBytes(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without an RNG was marked")
	}
	if rngsWithoutRateBytes(`<domain><devices><rng model="virtio"><backend model="random"/></rng></devices></domain>`) {
		t.Fatal("RNG without a rate was marked")
	}
	if !rngsWithoutRateBytes(`<domain><devices><rng model="virtio"><rate period="1000"/></rng></devices></domain>`) {
		t.Fatal("rate without bytes was not marked")
	}
	if !rngsWithoutRateBytes(`<domain><devices><rng model="virtio"><rate bytes="" period="1000"/></rng></devices></domain>`) {
		t.Fatal("blank bytes was not marked")
	}
	if !rngsWithoutRateBytes(`<domain><devices><rng model="virtio"><rate bytes="  " period="1000"/></rng></devices></domain>`) {
		t.Fatal("padded blank bytes was not marked")
	}
	if !rngsWithoutRateBytes(`<domain><devices><rng model="virtio"><rate bytes="0" period="1000"/></rng></devices></domain>`) {
		t.Fatal("zero bytes was not marked")
	}
	if !rngsWithoutRateBytes(`<domain><devices><rng model="virtio"><rate bytes="-1" period="1000"/></rng></devices></domain>`) {
		t.Fatal("negative bytes was not marked")
	}
	if !rngsWithoutRateBytes(`<domain><devices><rng model="virtio"><rate bytes="1.5" period="1000"/></rng></devices></domain>`) {
		t.Fatal("fractional bytes was not marked")
	}
	if rngsWithoutRateBytes(`<domain><devices><rng model="virtio"><rate bytes="1024" period=""/></rng></devices></domain>`) {
		t.Fatal("positive bytes with a blank period was marked")
	}
	for _, value := range []string{"1", "1024", " 2048 "} {
		if rngsWithoutRateBytes(`<domain><devices><rng model="virtio"><rate bytes="` + value + `" period="1000"/></rng></devices></domain>`) {
			t.Fatalf("positive bytes %q was marked", value)
		}
	}
	if !rngsWithoutRateBytes(`<domain><devices><rng model="virtio"><rate bytes="1024" period="1000"/></rng><rng model="virtio"><rate bytes="fast" period="1000"/></rng></devices></domain>`) {
		t.Fatal("a second RNG with invalid bytes was not marked")
	}
	if rngsWithoutRateBytes("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if rngsWithoutRateBytes("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingRNGRateBytes(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRNGRateBytes": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingrngratebytes", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明随机数速率字节", "bytes", "正整数", "不改设备", "data-tip", "没有写明随机数速率"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingrngratebytes", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "速率字节已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
