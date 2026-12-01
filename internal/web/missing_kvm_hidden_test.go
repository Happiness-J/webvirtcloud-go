package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingKVMHidden(t *testing.T) {
	if !missingKVMHidden(`<domain><features><acpi state="on"/><apic state="on"/><kvm><hidden state="off"/></kvm></features></domain>`) {
		t.Fatal("kvm hidden left off was not marked")
	}
	if !missingKVMHidden(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingKVMHidden(`<domain></domain>`) {
		t.Fatal("a definition without features was not marked")
	}
	if !missingKVMHidden(`<domain><features><kvm></kvm></features></domain>`) {
		t.Fatal("kvm without hidden was not marked")
	}
	if !missingKVMHidden(`<domain><features><hyperv><relaxed state="on"/></hyperv></features></domain>`) {
		t.Fatal("hyperv without kvm hidden was not marked")
	}
	if !missingKVMHidden(`<domain><features><kvm><hidden state=" OFF "/></kvm></features></domain>`) {
		t.Fatal("padded kvm hidden off was not marked")
	}
	if !missingKVMHidden(`<domain><features><kvm><hidden state="yes"/></kvm></features></domain>`) {
		t.Fatal("kvm hidden written as yes was not marked")
	}
	if !missingKVMHidden(`<domain><clock><timer name="kvmclock" present="yes"/></clock><features><kvm><hidden state="off"/></kvm></features></domain>`) {
		t.Fatal("kvmclock present with hidden off was not marked")
	}
	if missingKVMHidden(`<domain><features><apic state="off"/><kvm><hidden state="on"/></kvm><hyperv><relaxed state="off"/></hyperv></features></domain>`) {
		t.Fatal("kvm hidden on was marked despite apic and hyperv")
	}
	if missingKVMHidden(`<domain><features><kvm><hidden state="ON"/></kvm></features></domain>`) {
		t.Fatal("uppercase kvm hidden on was marked")
	}
	if missingKVMHidden("<not") {
		t.Fatal("invalid XML was marked")
	}
	if missingKVMHidden("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingKVMHidden(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingKVMHidden": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingkvmhidden", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有隐藏 KVM 身份", "hidden", "on", "不改特性", "data-tip", "CPUID", "kvmclock"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingkvmhidden", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "KVM 身份已隐藏") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
