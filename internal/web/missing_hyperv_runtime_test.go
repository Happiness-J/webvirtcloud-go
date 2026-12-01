package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingHyperVRuntime(t *testing.T) {
	if !missingHyperVRuntime(`<domain><features><acpi state="on"/><apic state="on"/><hyperv><relaxed state="on"/><vapic state="on"/><synic state="on"/><ipi state="on"/></hyperv></features></domain>`) {
		t.Fatal("hyperv without runtime was not marked")
	}
	if !missingHyperVRuntime(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingHyperVRuntime(`<domain></domain>`) {
		t.Fatal("a definition without features was not marked")
	}
	if !missingHyperVRuntime(`<domain><features><hyperv></hyperv></features></domain>`) {
		t.Fatal("hyperv without runtime was not marked")
	}
	if !missingHyperVRuntime(`<domain><features><hyperv><runtime state="off"/></hyperv></features></domain>`) {
		t.Fatal("runtime left off was not marked")
	}
	if !missingHyperVRuntime(`<domain><features><hyperv><runtime state=" OFF "/></hyperv></features></domain>`) {
		t.Fatal("padded runtime state off was not marked")
	}
	if !missingHyperVRuntime(`<domain><features><hyperv><runtime/></hyperv></features></domain>`) {
		t.Fatal("runtime without state on was not marked")
	}
	if !missingHyperVRuntime(`<domain><features><hyperv><runtime state="yes"/></hyperv></features></domain>`) {
		t.Fatal("runtime written as yes was not marked")
	}
	if missingHyperVRuntime(`<domain><features><apic state="off"/><hyperv><runtime state="on"/><relaxed state="off"/><vapic state="off"/><spinlocks state="off"/><synic state="off"/><stimer state="off"/><vpindex state="off"/><tlbflush state="off"/><ipi state="off"/><frequencies state="off"/><reset state="off"/><vendor_id value=""/></hyperv></features></domain>`) {
		t.Fatal("runtime on was marked despite frequencies, stimer, reset, and the other hyperv switches")
	}
	if missingHyperVRuntime(`<domain><features><hyperv><runtime state="ON"/></hyperv></features></domain>`) {
		t.Fatal("uppercase runtime on was marked")
	}
	if missingHyperVRuntime("<not") {
		t.Fatal("invalid XML was marked")
	}
	if missingHyperVRuntime("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingHyperVRuntime(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHyperVRuntime": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervruntime", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开 Hyper-V 运行时", "runtime", "on", "不改特性", "data-tip", "时钟频率", "合成运行时钟"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervruntime", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "Hyper-V 运行时已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
