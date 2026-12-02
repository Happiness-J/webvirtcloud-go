package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRNGsWithoutBackendModel(t *testing.T) {
	blank := rngsWithoutBackendModel(`<domain><devices><rng model="virtio"/></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio" {
		t.Fatalf("missing backend = %#v", blank)
	}
	emptyBackend := rngsWithoutBackendModel(`<domain><devices><rng model="virtio"><backend/></rng></devices></domain>`)
	if len(emptyBackend) != 1 || emptyBackend[0].Model != "virtio" {
		t.Fatalf("backend without model = %#v", emptyBackend)
	}
	whitespace := rngsWithoutBackendModel(`<domain><devices><rng model=" VIRTIO "><backend model="  "/></rng></devices></domain>`)
	if len(whitespace) != 1 || whitespace[0].Model != "virtio" {
		t.Fatalf("blank model = %#v", whitespace)
	}
	mixed := rngsWithoutBackendModel(`<domain><devices><rng model="virtio"><backend model="random"/></rng><rng model="virtio"><backend/></rng></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "virtio" {
		t.Fatalf("mixed = %#v", mixed)
	}
	for _, model := range []string{"random", "egd", "builtin"} {
		xmlText := `<domain><devices><rng model="virtio"><backend model="` + model + `"/></rng></devices></domain>`
		if got := rngsWithoutBackendModel(xmlText); got != nil {
			t.Fatalf("model %s was marked: %#v", model, got)
		}
	}
	if rngsWithoutBackendModel(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("missing rng was marked")
	}
	if rngsWithoutBackendModel("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if rngsWithoutBackendModel("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersRNGWithoutBackend(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"BlankRNGBackend": []blankRNGBackend{{Model: "virtio"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankrngbackend", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"随机数设备没有写明后端", "virtio", "默认后端", "不改随机数设备", "data-tip", "没有随机数设备"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankrngbackend", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已写明后端") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
