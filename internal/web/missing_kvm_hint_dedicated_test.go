package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingKVMHintDedicated(t *testing.T) {
	if !missingKVMHintDedicated(`<domain><features><acpi state="on"/><apic state="on"/><kvm><hint-dedicated state="off"/></kvm></features></domain>`) {
		t.Fatal("kvm hint-dedicated left off was not marked")
	}
	if !missingKVMHintDedicated(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingKVMHintDedicated(`<domain></domain>`) {
		t.Fatal("a definition without features was not marked")
	}
	if !missingKVMHintDedicated(`<domain><features><kvm></kvm></features></domain>`) {
		t.Fatal("kvm without hint-dedicated was not marked")
	}
	if !missingKVMHintDedicated(`<domain><features><kvm><hidden state="on"/></kvm></features></domain>`) {
		t.Fatal("kvm hidden without hint-dedicated was not marked")
	}
	if !missingKVMHintDedicated(`<domain><features><hyperv><relaxed state="on"/></hyperv></features></domain>`) {
		t.Fatal("hyperv without kvm hint-dedicated was not marked")
	}
	if !missingKVMHintDedicated(`<domain><features><kvm><hint-dedicated state=" OFF "/></kvm></features></domain>`) {
		t.Fatal("padded kvm hint-dedicated off was not marked")
	}
	if !missingKVMHintDedicated(`<domain><features><kvm><hint-dedicated state="yes"/></kvm></features></domain>`) {
		t.Fatal("kvm hint-dedicated written as yes was not marked")
	}
	if !missingKVMHintDedicated(`<domain><features><kvm><hidden state="on"/><hint-dedicated state="off"/></kvm></features></domain>`) {
		t.Fatal("kvm hidden on with hint-dedicated off was not marked")
	}
	if missingKVMHintDedicated(`<domain><features><apic state="off"/><kvm><hidden state="off"/><hint-dedicated state="on"/></kvm><hyperv><relaxed state="off"/></hyperv></features></domain>`) {
		t.Fatal("kvm hint-dedicated on was marked despite hidden and hyperv")
	}
	if missingKVMHintDedicated(`<domain><features><kvm><hint-dedicated state="ON"/></kvm></features></domain>`) {
		t.Fatal("uppercase kvm hint-dedicated on was marked")
	}
	if missingKVMHintDedicated("<not") {
		t.Fatal("invalid XML was marked")
	}
	if missingKVMHintDedicated("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingKVMHintDedicated(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingKVMHintDedicated": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingkvmhintdedicated", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开 KVM 独占提示", "hint-dedicated", "on", "不改特性", "data-tip", "共享核", "隐藏 KVM"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingkvmhintdedicated", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "KVM 独占提示已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
