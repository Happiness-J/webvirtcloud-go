package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingKVMPvIPI(t *testing.T) {
	if !missingKVMPvIPI(`<domain><features><acpi state="on"/><apic state="on"/><kvm><pv-ipi state="off"/></kvm></features></domain>`) {
		t.Fatal("kvm pv-ipi left off was not marked")
	}
	if !missingKVMPvIPI(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingKVMPvIPI(`<domain></domain>`) {
		t.Fatal("missing features were not marked")
	}
	if !missingKVMPvIPI(`<domain><features><kvm></kvm></features></domain>`) {
		t.Fatal("kvm without pv-ipi was not marked")
	}
	if !missingKVMPvIPI(`<domain><features><hyperv><ipi state="on"/></hyperv></features></domain>`) {
		t.Fatal("hyperv ipi without kvm pv-ipi was not marked")
	}
	if !missingKVMPvIPI(`<domain><features><hyperv><relaxed state="on"/></hyperv></features></domain>`) {
		t.Fatal("relaxed hyperv without kvm pv-ipi was not marked")
	}
	if !missingKVMPvIPI(`<domain><features><kvm><pv-ipi state=" OFF "/></kvm></features></domain>`) {
		t.Fatal("padded kvm pv-ipi off was not marked")
	}
	if !missingKVMPvIPI(`<domain><features><kvm><pv-ipi state="yes"/></kvm></features></domain>`) {
		t.Fatal("kvm pv-ipi written as yes was not marked")
	}
	if !missingKVMPvIPI(`<domain><features><hyperv><ipi state="on"/></hyperv><kvm><pv-ipi state="off"/></kvm></features></domain>`) {
		t.Fatal("hyperv ipi on with kvm pv-ipi off was not marked")
	}
	if missingKVMPvIPI(`<domain><features><apic state="off"/><kvm><poll-control state="off"/><pv-ipi state="on"/></kvm><hyperv><ipi state="off"/></hyperv></features></domain>`) {
		t.Fatal("kvm pv-ipi on was marked despite poll-control and hyperv ipi")
	}
	if missingKVMPvIPI(`<domain><features><kvm><pv-ipi state="ON"/></kvm></features></domain>`) {
		t.Fatal("uppercase kvm pv-ipi on was marked")
	}
	if missingKVMPvIPI("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if missingKVMPvIPI("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingKVMPvIPI(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingKVMPvIPI": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingkvmpvipi", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开 KVM 半虚拟中断", "pv-ipi", "on", "不改特性", "data-tip", "完整路径", "处理器间中断"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingkvmpvipi", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "KVM 半虚拟中断已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
