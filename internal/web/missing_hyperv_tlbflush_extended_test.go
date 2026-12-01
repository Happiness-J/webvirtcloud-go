package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingHyperVTLBFlushExtended(t *testing.T) {
	if !missingHyperVTLBFlushExtended(`<domain><features><acpi state="on"/><apic state="on"/><hyperv><tlbflush state="on"/></hyperv></features></domain>`) {
		t.Fatal("tlbflush without extended was not marked")
	}
	if !missingHyperVTLBFlushExtended(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingHyperVTLBFlushExtended(`<domain></domain>`) {
		t.Fatal("a definition without features was not marked")
	}
	if !missingHyperVTLBFlushExtended(`<domain><features><hyperv></hyperv></features></domain>`) {
		t.Fatal("hyperv without tlbflush was not marked")
	}
	if !missingHyperVTLBFlushExtended(`<domain><features><hyperv><tlbflush state="on" extended="off"/></hyperv></features></domain>`) {
		t.Fatal("tlbflush extended left off was not marked")
	}
	if !missingHyperVTLBFlushExtended(`<domain><features><hyperv><tlbflush state="off" extended=" OFF "/></hyperv></features></domain>`) {
		t.Fatal("padded tlbflush extended off was not marked")
	}
	if !missingHyperVTLBFlushExtended(`<domain><features><hyperv><tlbflush state="on"/></hyperv></features></domain>`) {
		t.Fatal("tlbflush without extended on was not marked")
	}
	if !missingHyperVTLBFlushExtended(`<domain><features><hyperv><tlbflush state="on" extended="yes"/></hyperv></features></domain>`) {
		t.Fatal("tlbflush extended written as yes was not marked")
	}
	if missingHyperVTLBFlushExtended(`<domain><features><apic state="off"/><hyperv><tlbflush state="off" extended="on"/><vapic state="off"/><relaxed state="off"/></hyperv></features></domain>`) {
		t.Fatal("tlbflush extended on was marked despite tlbflush state and vapic")
	}
	if missingHyperVTLBFlushExtended(`<domain><features><hyperv><tlbflush state="off" extended="ON"/></hyperv></features></domain>`) {
		t.Fatal("uppercase tlbflush extended on was marked")
	}
	if missingHyperVTLBFlushExtended("<not") {
		t.Fatal("invalid XML was marked")
	}
	if missingHyperVTLBFlushExtended("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingHyperVTLBFlushExtended(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHyperVTLBFlushExtended": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervtlbflushextended", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"Hyper-V 页表刷新没有扩展模式", "extended", "on", "不改特性", "data-tip", "本处理器", "刷新缓存"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervtlbflushextended", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "Hyper-V 页表刷新扩展模式已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
