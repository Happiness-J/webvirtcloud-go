package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDefaultCPUMode(t *testing.T) {
	empty := `<domain><cpu mode=""/></domain>`
	got := defaultCPUMode(empty)
	if got == nil || got.Mode != "default" {
		t.Fatalf("empty mode = %#v", got)
	}
	if defaultCPUMode(`<domain></domain>`) == nil {
		t.Fatal("definition without a cpu element was not marked")
	}
	custom := defaultCPUMode(`<domain><cpu mode="custom" match="exact"><model>Skylake-Client</model></cpu></domain>`)
	if custom == nil || custom.Mode != "custom" {
		t.Fatalf("custom mode = %#v", custom)
	}
	hostModel := defaultCPUMode(`<domain><cpu mode="host-model"/></domain>`)
	if hostModel == nil || hostModel.Mode != "host-model" {
		t.Fatalf("host-model = %#v", hostModel)
	}
	if defaultCPUMode(`<domain><cpu mode="host-passthrough"/></domain>`) != nil {
		t.Fatal("host-passthrough was marked")
	}
	if defaultCPUMode(`<domain><cpu mode=" host-passthrough "/></domain>`) != nil {
		t.Fatal("padded host-passthrough was marked")
	}
	if defaultCPUMode("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if defaultCPUMode("") != nil {
		t.Fatal("empty definition was listed")
	}
}

func TestVMDetailRendersDefaultCPUMode(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"DefaultCPU": &cpuModeNotice{Mode: "custom"},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "defaultcpu", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"CPU 仍是默认模式", "custom", "host-passthrough", "不改模式"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "defaultcpu", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已使用 host-passthrough") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
