package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingHyperVReenlightenment(t *testing.T) {
	if !missingHyperVReenlightenment(`<domain><features><acpi state="on"/><apic state="on"/><hyperv><relaxed state="on"/><synic state="on"/><runtime state="on"/></hyperv></features></domain>`) {
		t.Fatal("hyperv without reenlightenment was not marked")
	}
	if !missingHyperVReenlightenment(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingHyperVReenlightenment(`<domain></domain>`) {
		t.Fatal("a definition without features was not marked")
	}
	if !missingHyperVReenlightenment(`<domain><features><hyperv></hyperv></features></domain>`) {
		t.Fatal("hyperv without reenlightenment was not marked")
	}
	if !missingHyperVReenlightenment(`<domain><features><hyperv><reenlightenment state="off"/></hyperv></features></domain>`) {
		t.Fatal("reenlightenment left off was not marked")
	}
	if !missingHyperVReenlightenment(`<domain><features><hyperv><reenlightenment state=" OFF "/></hyperv></features></domain>`) {
		t.Fatal("padded reenlightenment state off was not marked")
	}
	if !missingHyperVReenlightenment(`<domain><features><hyperv><reenlightenment/></hyperv></features></domain>`) {
		t.Fatal("reenlightenment without state on was not marked")
	}
	if !missingHyperVReenlightenment(`<domain><features><hyperv><reenlightenment state="yes"/></hyperv></features></domain>`) {
		t.Fatal("reenlightenment written as yes was not marked")
	}
	if missingHyperVReenlightenment(`<domain><features><apic state="off"/><hyperv><reenlightenment state="on"/><relaxed state="off"/><synic state="off"/><runtime state="off"/><frequencies state="off"/><stimer state="off"/><reset state="off"/><vendor_id value=""/></hyperv></features></domain>`) {
		t.Fatal("reenlightenment on was marked despite relaxed timing, synic, and runtime")
	}
	if missingHyperVReenlightenment(`<domain><features><hyperv><reenlightenment state="ON"/></hyperv></features></domain>`) {
		t.Fatal("uppercase reenlightenment on was marked")
	}
	if missingHyperVReenlightenment("<not") {
		t.Fatal("invalid XML was marked")
	}
	if missingHyperVReenlightenment("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingHyperVReenlightenment(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHyperVReenlightenment": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervreenlightenment", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开 Hyper-V 再启蒙", "reenlightenment", "on", "不改特性", "data-tip", "放松计时", "旧启蒙"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervreenlightenment", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "Hyper-V 再启蒙已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
