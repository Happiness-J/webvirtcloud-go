package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingKVMDirtyRing(t *testing.T) {
	if !missingKVMDirtyRing(`<domain><features><acpi state="on"/><apic state="on"/><kvm><dirty-ring state="off"/></kvm></features></domain>`) {
		t.Fatal("kvm dirty-ring left off was not marked")
	}
	if !missingKVMDirtyRing(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingKVMDirtyRing(`<domain></domain>`) {
		t.Fatal("missing features were not marked")
	}
	if !missingKVMDirtyRing(`<domain><features><kvm></kvm></features></domain>`) {
		t.Fatal("kvm without dirty-ring was not marked")
	}
	if !missingKVMDirtyRing(`<domain><features><kvm><pv-ipi state="on"/></kvm></features></domain>`) {
		t.Fatal("kvm pv-ipi without dirty-ring was not marked")
	}
	if !missingKVMDirtyRing(`<domain><features><hyperv><relaxed state="on"/></hyperv></features></domain>`) {
		t.Fatal("relaxed hyperv without kvm dirty-ring was not marked")
	}
	if !missingKVMDirtyRing(`<domain><features><kvm><dirty-ring state=" OFF "/></kvm></features></domain>`) {
		t.Fatal("padded kvm dirty-ring off was not marked")
	}
	if !missingKVMDirtyRing(`<domain><features><kvm><dirty-ring state="yes"/></kvm></features></domain>`) {
		t.Fatal("kvm dirty-ring written as yes was not marked")
	}
	if !missingKVMDirtyRing(`<domain><features><kvm><pv-ipi state="on"/><dirty-ring state="off"/></kvm></features></domain>`) {
		t.Fatal("kvm pv-ipi on with dirty-ring off was not marked")
	}
	if missingKVMDirtyRing(`<domain><features><apic state="off"/><kvm><pv-ipi state="off"/><dirty-ring state="on"/></kvm><hyperv><ipi state="off"/></hyperv></features></domain>`) {
		t.Fatal("kvm dirty-ring on was marked despite pv-ipi and hyperv")
	}
	if missingKVMDirtyRing(`<domain><features><kvm><dirty-ring state="ON"/></kvm></features></domain>`) {
		t.Fatal("uppercase kvm dirty-ring on was marked")
	}
	if missingKVMDirtyRing("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if missingKVMDirtyRing("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingKVMDirtyRing(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingKVMDirtyRing": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingkvmdirtyring", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开 KVM 脏页环", "dirty-ring", "on", "不改特性", "data-tip", "位图", "半虚拟中断"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingkvmdirtyring", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "KVM 脏页环已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
