package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingHyperVIPI(t *testing.T) {
	if !missingHyperVIPI(`<domain><features><acpi state="on"/><apic state="on"/><hyperv><relaxed state="on"/><vapic state="on"/><synic state="on"/><tlbflush state="on"/></hyperv></features></domain>`) {
		t.Fatal("hyperv without ipi was not marked")
	}
	if !missingHyperVIPI(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingHyperVIPI(`<domain></domain>`) {
		t.Fatal("a definition without features was not marked")
	}
	if !missingHyperVIPI(`<domain><features><hyperv></hyperv></features></domain>`) {
		t.Fatal("hyperv without ipi was not marked")
	}
	if !missingHyperVIPI(`<domain><features><hyperv><ipi state="off"/></hyperv></features></domain>`) {
		t.Fatal("ipi left off was not marked")
	}
	if !missingHyperVIPI(`<domain><features><hyperv><ipi state=" OFF "/></hyperv></features></domain>`) {
		t.Fatal("padded ipi state off was not marked")
	}
	if !missingHyperVIPI(`<domain><features><hyperv><ipi/></hyperv></features></domain>`) {
		t.Fatal("ipi without state on was not marked")
	}
	if !missingHyperVIPI(`<domain><features><hyperv><ipi state="yes"/></hyperv></features></domain>`) {
		t.Fatal("ipi written as yes was not marked")
	}
	if missingHyperVIPI(`<domain><features><apic state="off"/><hyperv><ipi state="on"/><relaxed state="off"/><vapic state="off"/><spinlocks state="off"/><synic state="off"/><stimer state="off"/><vpindex state="off"/><tlbflush state="off"/></hyperv></features><cpu mode="host-model" check="partial" migratable="on"><feature policy="disable" name="hypervisor"/></cpu></domain>`) {
		t.Fatal("ipi on was marked despite tlbflush, vapic, synic, stimer, vpindex, relaxed, spinlocks, and cpu mode")
	}
	if missingHyperVIPI(`<domain><features><hyperv><ipi state="ON"/></hyperv></features></domain>`) {
		t.Fatal("uppercase ipi on was marked")
	}
	if missingHyperVIPI("<not") {
		t.Fatal("invalid XML was marked")
	}
	if missingHyperVIPI("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingHyperVIPI(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHyperVIPI": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervipi", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开 Hyper-V 处理器间中断", "ipi", "on", "不改特性", "data-tip", "刷新缓存", "跨 vCPU"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervipi", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "Hyper-V 处理器间中断已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
