package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingPS2(t *testing.T) {
	if !missingPS2(`<domain><features><acpi state="on"/></features></domain>`) {
		t.Fatal("features without ps2 were not marked")
	}
	if !missingPS2(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingPS2(`<domain></domain>`) {
		t.Fatal("missing features were not marked")
	}
	if !missingPS2(`<domain><features><ps2/></features></domain>`) {
		t.Fatal("ps2 without state was not marked")
	}
	if !missingPS2(`<domain><features><ps2 state=""/></features></domain>`) {
		t.Fatal("blank ps2 state was not marked")
	}
	if !missingPS2(`<domain><features><ps2 state=" off "/></features></domain>`) {
		t.Fatal("padded ps2 off was not marked")
	}
	if !missingPS2(`<domain><features><ps2 state="enabled"/></features></domain>`) {
		t.Fatal("ps2 written as enabled was not marked")
	}
	if !missingPS2(`<domain><devices><input type="tablet" bus="usb"/></devices><features><acpi state="on"/></features></domain>`) {
		t.Fatal("usb tablet without ps2 was not marked")
	}
	if missingPS2(`<domain><features><ps2 state="on"/></features></domain>`) {
		t.Fatal("ps2 on was marked")
	}
	if missingPS2(`<domain><features><ps2 state=" ON "/></features></domain>`) {
		t.Fatal("padded uppercase ps2 on was marked")
	}
	if missingPS2("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if missingPS2("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingPS2(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingPS2": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingps2", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开 PS/2", "ps2", "on", "不改特性", "data-tip", "PS/2 控制器", "没有指针平板"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingps2", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "PS/2 已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
