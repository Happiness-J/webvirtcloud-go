package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingHyperVXMMInput(t *testing.T) {
	if !missingHyperVXMMInput(`<domain><features><acpi state="on"/><apic state="on"/><hyperv><avic state="on"/><evmcs state="on"/><vapic state="on"/></hyperv></features></domain>`) {
		t.Fatal("hyperv without xmm_input was not marked")
	}
	if !missingHyperVXMMInput(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingHyperVXMMInput(`<domain></domain>`) {
		t.Fatal("a definition without features was not marked")
	}
	if !missingHyperVXMMInput(`<domain><features><hyperv></hyperv></features></domain>`) {
		t.Fatal("hyperv without xmm_input was not marked")
	}
	if !missingHyperVXMMInput(`<domain><features><hyperv><xmm_input state="off"/></hyperv></features></domain>`) {
		t.Fatal("xmm_input left off was not marked")
	}
	if !missingHyperVXMMInput(`<domain><features><hyperv><xmm_input state=" OFF "/></hyperv></features></domain>`) {
		t.Fatal("padded xmm_input state off was not marked")
	}
	if !missingHyperVXMMInput(`<domain><features><hyperv><xmm_input/></hyperv></features></domain>`) {
		t.Fatal("xmm_input without state on was not marked")
	}
	if !missingHyperVXMMInput(`<domain><features><hyperv><xmm_input state="yes"/></hyperv></features></domain>`) {
		t.Fatal("xmm_input written as yes was not marked")
	}
	if missingHyperVXMMInput(`<domain><features><apic state="off"/><hyperv><xmm_input state="on"/><ipi state="off"/><relaxed state="off"/></hyperv></features></domain>`) {
		t.Fatal("xmm_input on was marked despite ipi")
	}
	if missingHyperVXMMInput(`<domain><features><hyperv><xmm_input state="ON"/></hyperv></features></domain>`) {
		t.Fatal("uppercase xmm_input on was marked")
	}
	if missingHyperVXMMInput("<not") {
		t.Fatal("invalid XML was marked")
	}
	if missingHyperVXMMInput("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingHyperVXMMInput(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHyperVXMMInput": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervxmminput", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开 Hyper-V 宽寄存器入参", "xmm_input", "on", "不改特性", "data-tip", "XMM", "处理器间中断"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervxmminput", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "Hyper-V 宽寄存器入参已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
