package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingAsyncTeardown(t *testing.T) {
	if !missingAsyncTeardown(`<domain><features><acpi state="on"/></features></domain>`) {
		t.Fatal("features without async-teardown were not marked")
	}
	if !missingAsyncTeardown(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingAsyncTeardown(`<domain></domain>`) {
		t.Fatal("missing features were not marked")
	}
	if !missingAsyncTeardown(`<domain><features><async-teardown/></features></domain>`) {
		t.Fatal("async-teardown without state was not marked")
	}
	if !missingAsyncTeardown(`<domain><features><async-teardown state=""/></features></domain>`) {
		t.Fatal("blank async-teardown state was not marked")
	}
	if !missingAsyncTeardown(`<domain><features><async-teardown state=" off "/></features></domain>`) {
		t.Fatal("padded async-teardown off was not marked")
	}
	if !missingAsyncTeardown(`<domain><features><async-teardown state="enabled"/></features></domain>`) {
		t.Fatal("async-teardown written as enabled was not marked")
	}
	if !missingAsyncTeardown(`<domain><features><acpi state="on"/><smm state="on"/><vmcoreinfo state="on"/></features></domain>`) {
		t.Fatal("acpi smm and vmcoreinfo without async-teardown were not marked")
	}
	if missingAsyncTeardown(`<domain><features><async-teardown state="on"/></features></domain>`) {
		t.Fatal("async-teardown on was marked")
	}
	if missingAsyncTeardown(`<domain><features><async-teardown state=" ON "/></features></domain>`) {
		t.Fatal("padded uppercase async-teardown on was marked")
	}
	if missingAsyncTeardown("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if missingAsyncTeardown("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingAsyncTeardown(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingAsyncTeardown": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingasynctearown", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开异步拆除", "async-teardown", "on", "不改特性", "data-tip", "同步", "没有打开 ACPI"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingasynctearown", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "异步拆除已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
