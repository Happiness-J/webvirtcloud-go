package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingHyperVEMSRBitmap(t *testing.T) {
	if !missingHyperVEMSRBitmap(`<domain><features><acpi state="on"/><apic state="on"/><hyperv><avic state="on"/><evmcs state="on"/><vapic state="on"/></hyperv></features></domain>`) {
		t.Fatal("hyperv without emsr_bitmap was not marked")
	}
	if !missingHyperVEMSRBitmap(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingHyperVEMSRBitmap(`<domain></domain>`) {
		t.Fatal("a definition without features was not marked")
	}
	if !missingHyperVEMSRBitmap(`<domain><features><hyperv></hyperv></features></domain>`) {
		t.Fatal("hyperv without emsr_bitmap was not marked")
	}
	if !missingHyperVEMSRBitmap(`<domain><features><hyperv><emsr_bitmap state="off"/></hyperv></features></domain>`) {
		t.Fatal("emsr_bitmap left off was not marked")
	}
	if !missingHyperVEMSRBitmap(`<domain><features><hyperv><emsr_bitmap state=" OFF "/></hyperv></features></domain>`) {
		t.Fatal("padded emsr_bitmap state off was not marked")
	}
	if !missingHyperVEMSRBitmap(`<domain><features><hyperv><emsr_bitmap/></hyperv></features></domain>`) {
		t.Fatal("emsr_bitmap without state on was not marked")
	}
	if !missingHyperVEMSRBitmap(`<domain><features><hyperv><emsr_bitmap state="yes"/></hyperv></features></domain>`) {
		t.Fatal("emsr_bitmap written as yes was not marked")
	}
	if missingHyperVEMSRBitmap(`<domain><features><apic state="off"/><hyperv><emsr_bitmap state="on"/><avic state="off"/><evmcs state="off"/><vapic state="off"/><relaxed state="off"/></hyperv></features></domain>`) {
		t.Fatal("emsr_bitmap on was marked despite avic and evmcs")
	}
	if missingHyperVEMSRBitmap(`<domain><features><hyperv><emsr_bitmap state="ON"/></hyperv></features></domain>`) {
		t.Fatal("uppercase emsr_bitmap on was marked")
	}
	if missingHyperVEMSRBitmap("<not") {
		t.Fatal("invalid XML was marked")
	}
	if missingHyperVEMSRBitmap("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingHyperVEMSRBitmap(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHyperVEMSRBitmap": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervemsrbitmap", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开 Hyper-V 扩展 MSR 位图", "emsr_bitmap", "on", "不改特性", "data-tip", "模型专用寄存器", "嵌套虚拟化"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervemsrbitmap", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "Hyper-V 扩展 MSR 位图已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
