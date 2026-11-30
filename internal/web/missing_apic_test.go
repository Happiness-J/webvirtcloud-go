package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingAPIC(t *testing.T) {
	if !missingAPIC(`<domain><features><acpi/></features></domain>`) {
		t.Fatal("features without apic were not marked")
	}
	if !missingAPIC(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingAPIC(`<domain></domain>`) {
		t.Fatal("a definition without features was not marked")
	}
	if !missingAPIC(`<domain><features><apic state="off"/><acpi/></features></domain>`) {
		t.Fatal("apic state off was not marked")
	}
	if !missingAPIC(`<domain><features><apic state=" OFF "/></features></domain>`) {
		t.Fatal("padded apic state off was not marked")
	}
	if !missingAPIC(`<domain><features><apic/></features></domain>`) {
		t.Fatal("apic without state on was not marked")
	}
	if missingAPIC(`<domain><features><apic state="on"/></features></domain>`) {
		t.Fatal("apic on was marked")
	}
	if missingAPIC(`<domain><features><apic state="ON"/><acpi/></features></domain>`) {
		t.Fatal("uppercase apic on was marked")
	}
	if missingAPIC("<not") {
		t.Fatal("invalid XML was marked")
	}
	if missingAPIC("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingAPIC(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingAPIC": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingapic", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开 APIC", "中断模型", "不改特性", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingapic", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "APIC 已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
