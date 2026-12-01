package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingHyperVAVIC(t *testing.T) {
	if !missingHyperVAVIC(`<domain><features><acpi state="on"/><apic state="on"/><hyperv><vapic state="on"/><relaxed state="on"/><synic state="on"/></hyperv></features></domain>`) {
		t.Fatal("hyperv without avic was not marked")
	}
	if !missingHyperVAVIC(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingHyperVAVIC(`<domain></domain>`) {
		t.Fatal("a definition without features was not marked")
	}
	if !missingHyperVAVIC(`<domain><features><hyperv></hyperv></features></domain>`) {
		t.Fatal("hyperv without avic was not marked")
	}
	if !missingHyperVAVIC(`<domain><features><hyperv><avic state="off"/></hyperv></features></domain>`) {
		t.Fatal("avic left off was not marked")
	}
	if !missingHyperVAVIC(`<domain><features><hyperv><avic state=" OFF "/></hyperv></features></domain>`) {
		t.Fatal("padded avic state off was not marked")
	}
	if !missingHyperVAVIC(`<domain><features><hyperv><avic/></hyperv></features></domain>`) {
		t.Fatal("avic without state on was not marked")
	}
	if !missingHyperVAVIC(`<domain><features><hyperv><avic state="yes"/></hyperv></features></domain>`) {
		t.Fatal("avic written as yes was not marked")
	}
	if missingHyperVAVIC(`<domain><features><apic state="off"/><hyperv><avic state="on"/><vapic state="off"/><relaxed state="off"/><synic state="off"/><runtime state="off"/><reset state="off"/><vendor_id value=""/></hyperv></features></domain>`) {
		t.Fatal("avic on was marked despite vapic, relaxed timing, and synic")
	}
	if missingHyperVAVIC(`<domain><features><hyperv><avic state="ON"/></hyperv></features></domain>`) {
		t.Fatal("uppercase avic on was marked")
	}
	if missingHyperVAVIC("<not") {
		t.Fatal("invalid XML was marked")
	}
	if missingHyperVAVIC("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingHyperVAVIC(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHyperVAVIC": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervavic", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开 Hyper-V 高级虚拟中断", "avic", "on", "不改特性", "data-tip", "虚拟中断", "退出到宿主机"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervavic", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "Hyper-V 高级虚拟中断已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
