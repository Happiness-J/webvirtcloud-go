package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingHyperVEVMCS(t *testing.T) {
	if !missingHyperVEVMCS(`<domain><features><acpi state="on"/><apic state="on"/><hyperv><vapic state="on"/><relaxed state="on"/><synic state="on"/></hyperv></features></domain>`) {
		t.Fatal("hyperv without evmcs was not marked")
	}
	if !missingHyperVEVMCS(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingHyperVEVMCS(`<domain></domain>`) {
		t.Fatal("a definition without features was not marked")
	}
	if !missingHyperVEVMCS(`<domain><features><hyperv></hyperv></features></domain>`) {
		t.Fatal("hyperv without evmcs was not marked")
	}
	if !missingHyperVEVMCS(`<domain><features><hyperv><evmcs state="off"/></hyperv></features></domain>`) {
		t.Fatal("evmcs left off was not marked")
	}
	if !missingHyperVEVMCS(`<domain><features><hyperv><evmcs state=" OFF "/></hyperv></features></domain>`) {
		t.Fatal("padded evmcs state off was not marked")
	}
	if !missingHyperVEVMCS(`<domain><features><hyperv><evmcs/></hyperv></features></domain>`) {
		t.Fatal("evmcs without state on was not marked")
	}
	if !missingHyperVEVMCS(`<domain><features><hyperv><evmcs state="yes"/></hyperv></features></domain>`) {
		t.Fatal("evmcs written as yes was not marked")
	}
	if missingHyperVEVMCS(`<domain><features><apic state="off"/><hyperv><evmcs state="on"/><vapic state="off"/><relaxed state="off"/><synic state="off"/><runtime state="off"/><reset state="off"/><vendor_id value=""/></hyperv></features></domain>`) {
		t.Fatal("evmcs on was marked despite vapic, relaxed timing, and synic")
	}
	if missingHyperVEVMCS(`<domain><features><hyperv><evmcs state="ON"/></hyperv></features></domain>`) {
		t.Fatal("uppercase evmcs on was marked")
	}
	if missingHyperVEVMCS("<not") {
		t.Fatal("invalid XML was marked")
	}
	if missingHyperVEVMCS("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingHyperVEVMCS(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHyperVEVMCS": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervevmcs", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开 Hyper-V 嵌套虚拟化", "evmcs", "on", "不改特性", "data-tip", "虚拟中断", "软件路径"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervevmcs", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "Hyper-V 嵌套虚拟化已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
