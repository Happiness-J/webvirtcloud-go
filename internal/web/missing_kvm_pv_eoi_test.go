package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingKVMPvEOI(t *testing.T) {
	if !missingKVMPvEOI(`<domain><features><acpi state="on"/><apic eoi="on"/><kvm><pv-eoi state="off"/></kvm></features></domain>`) {
		t.Fatal("kvm pv-eoi left off was not marked")
	}
	if !missingKVMPvEOI(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingKVMPvEOI(`<domain></domain>`) {
		t.Fatal("missing features were not marked")
	}
	if !missingKVMPvEOI(`<domain><features><kvm></kvm></features></domain>`) {
		t.Fatal("kvm without pv-eoi was not marked")
	}
	if !missingKVMPvEOI(`<domain><features><apic eoi="on"/></features></domain>`) {
		t.Fatal("apic eoi without kvm pv-eoi was not marked")
	}
	if !missingKVMPvEOI(`<domain><features><kvm><poll-control state="on"/></kvm></features></domain>`) {
		t.Fatal("kvm poll-control without pv-eoi was not marked")
	}
	if !missingKVMPvEOI(`<domain><features><kvm><pv-eoi state=" OFF "/></kvm></features></domain>`) {
		t.Fatal("padded kvm pv-eoi off was not marked")
	}
	if !missingKVMPvEOI(`<domain><features><kvm><pv-eoi state="yes"/></kvm></features></domain>`) {
		t.Fatal("kvm pv-eoi written as yes was not marked")
	}
	if !missingKVMPvEOI(`<domain><features><apic eoi="on"/><kvm><poll-control state="on"/><pv-eoi state="off"/></kvm></features></domain>`) {
		t.Fatal("apic eoi and poll-control on with kvm pv-eoi off was not marked")
	}
	if missingKVMPvEOI(`<domain><features><apic eoi="off"/><kvm><poll-control state="off"/><pv-eoi state="on"/></kvm></features></domain>`) {
		t.Fatal("kvm pv-eoi on was marked despite apic eoi and poll-control")
	}
	if missingKVMPvEOI(`<domain><features><kvm><pv-eoi state="ON"/></kvm></features></domain>`) {
		t.Fatal("uppercase kvm pv-eoi on was marked")
	}
	if missingKVMPvEOI("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if missingKVMPvEOI("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingKVMPvEOI(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingKVMPvEOI": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingkvmpveoi", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开 KVM 中断结束优化", "pv-eoi", "on", "不改特性", "data-tip", "APIC", "轮询控制"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingkvmpveoi", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "KVM 中断结束优化已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
