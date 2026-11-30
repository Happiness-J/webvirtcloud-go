package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingACPI(t *testing.T) {
	if !missingACPI(`<domain><features><apic/></features></domain>`) {
		t.Fatal("features without acpi were not marked")
	}
	if !missingACPI(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingACPI(`<domain></domain>`) {
		t.Fatal("a definition without features was not marked")
	}
	if !missingACPI(`<domain><features><acpi state="off"/><apic/></features></domain>`) {
		t.Fatal("acpi state off was not marked")
	}
	if !missingACPI(`<domain><features><acpi state=" OFF "/></features></domain>`) {
		t.Fatal("padded acpi state off was not marked")
	}
	if !missingACPI(`<domain><features><acpi/></features></domain>`) {
		t.Fatal("acpi without state on was not marked")
	}
	if missingACPI(`<domain><features><acpi state="on"/></features></domain>`) {
		t.Fatal("acpi on was marked")
	}
	if missingACPI(`<domain><features><acpi state="ON"/><hyperv/></features></domain>`) {
		t.Fatal("uppercase acpi on was marked")
	}
	if missingACPI("<not") {
		t.Fatal("invalid XML was marked")
	}
	if missingACPI("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingACPI(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingACPI": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingacpi", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开 ACPI", "关机按钮", "不改特性", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingacpi", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "ACPI 已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
