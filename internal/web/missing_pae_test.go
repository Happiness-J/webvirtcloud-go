package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingPAE(t *testing.T) {
	if !missingPAE(`<domain><features><acpi/><apic/></features></domain>`) {
		t.Fatal("features without pae were not marked")
	}
	if !missingPAE(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingPAE(`<domain></domain>`) {
		t.Fatal("a definition without features was not marked")
	}
	if !missingPAE(`<domain><features><pae state="off"/><apic/></features></domain>`) {
		t.Fatal("pae state off was not marked")
	}
	if !missingPAE(`<domain><features><pae state=" OFF "/></features></domain>`) {
		t.Fatal("padded pae state off was not marked")
	}
	if !missingPAE(`<domain><features><pae/></features></domain>`) {
		t.Fatal("pae without state on was not marked")
	}
	if missingPAE(`<domain><features><pae state="on"/></features></domain>`) {
		t.Fatal("pae on was marked")
	}
	if missingPAE(`<domain><features><pae state="ON"/><acpi/></features></domain>`) {
		t.Fatal("uppercase pae on was marked")
	}
	if missingPAE("<not") {
		t.Fatal("invalid XML was marked")
	}
	if missingPAE("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingPAE(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingPAE": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingpae", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开 PAE", "4 GiB", "不改特性", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingpae", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "PAE 已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
