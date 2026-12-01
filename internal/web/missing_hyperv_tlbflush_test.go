package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingHyperVTLBFlush(t *testing.T) {
	if !missingHyperVTLBFlush(`<domain><features><acpi state="on"/><apic state="on"/><hyperv><relaxed state="on"/><vapic state="on"/><synic state="on"/></hyperv></features></domain>`) {
		t.Fatal("hyperv without tlbflush was not marked")
	}
	if !missingHyperVTLBFlush(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingHyperVTLBFlush(`<domain></domain>`) {
		t.Fatal("a definition without features was not marked")
	}
	if !missingHyperVTLBFlush(`<domain><features><hyperv></hyperv></features></domain>`) {
		t.Fatal("hyperv without tlbflush was not marked")
	}
	if !missingHyperVTLBFlush(`<domain><features><hyperv><tlbflush state="off"/></hyperv></features></domain>`) {
		t.Fatal("tlbflush left off was not marked")
	}
	if !missingHyperVTLBFlush(`<domain><features><hyperv><tlbflush state=" OFF "/></hyperv></features></domain>`) {
		t.Fatal("padded tlbflush state off was not marked")
	}
	if !missingHyperVTLBFlush(`<domain><features><hyperv><tlbflush/></hyperv></features></domain>`) {
		t.Fatal("tlbflush without state on was not marked")
	}
	if !missingHyperVTLBFlush(`<domain><features><hyperv><tlbflush state="yes"/></hyperv></features></domain>`) {
		t.Fatal("tlbflush written as yes was not marked")
	}
	if missingHyperVTLBFlush(`<domain><features><apic state="off"/><hyperv><tlbflush state="on"/><relaxed state="off"/><vapic state="off"/><spinlocks state="off"/><synic state="off"/><stimer state="off"/><vpindex state="off"/></hyperv></features><cpu mode="host-model" check="partial" migratable="on"><feature policy="disable" name="hypervisor"/></cpu></domain>`) {
		t.Fatal("tlbflush on was marked despite vapic, synic, stimer, vpindex, relaxed, spinlocks, and cpu mode")
	}
	if missingHyperVTLBFlush(`<domain><features><hyperv><tlbflush state="ON"/></hyperv></features></domain>`) {
		t.Fatal("uppercase tlbflush on was marked")
	}
	if missingHyperVTLBFlush("<not") {
		t.Fatal("invalid XML was marked")
	}
	if missingHyperVTLBFlush("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingHyperVTLBFlush(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHyperVTLBFlush": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervtlbflush", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开 Hyper-V 刷新缓存", "tlbflush", "on", "不改特性", "data-tip", "虚拟中断", "页表"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervtlbflush", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "Hyper-V 刷新缓存已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
