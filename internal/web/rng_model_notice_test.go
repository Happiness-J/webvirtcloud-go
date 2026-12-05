package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRNGsWithoutModel(t *testing.T) {
	if rngsWithoutModel(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without an RNG was marked")
	}
	if !rngsWithoutModel(`<domain><devices><rng><backend model="random"></backend></rng></devices></domain>`) {
		t.Fatal("RNG without a model was not marked")
	}
	if !rngsWithoutModel(`<domain><devices><rng model="other"><rate bytes="1024" period="1000"></rate></rng></devices></domain>`) {
		t.Fatal("unknown model was not marked")
	}
	for _, model := range []string{"virtio", "virtio-transitional", "virtio-non-transitional"} {
		if rngsWithoutModel(`<domain><devices><rng model="` + model + `"><backend model="random"></backend></rng></devices></domain>`) {
			t.Fatalf("%s was marked", model)
		}
	}
	if rngsWithoutModel("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if rngsWithoutModel("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingRNGModel(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRNGModel": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingrngmodel", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明随机数设备型号", "model", "virtio", "不改设备", "data-tip", "随机数设备没有写明后端"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingrngmodel", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有随机数设备") {
		t.Fatal("empty data rendered the missing notice")
	}
}
