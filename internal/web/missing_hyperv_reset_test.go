package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingHyperVReset(t *testing.T) {
	if !missingHyperVReset(`<domain><features><acpi state="on"/><apic state="on"/><hyperv><relaxed state="on"/><vapic state="on"/><synic state="on"/><ipi state="on"/></hyperv></features></domain>`) {
		t.Fatal("hyperv without reset was not marked")
	}
	if !missingHyperVReset(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingHyperVReset(`<domain></domain>`) {
		t.Fatal("a definition without features was not marked")
	}
	if !missingHyperVReset(`<domain><features><hyperv></hyperv></features></domain>`) {
		t.Fatal("hyperv without reset was not marked")
	}
	if !missingHyperVReset(`<domain><features><hyperv><reset state="off"/></hyperv></features></domain>`) {
		t.Fatal("reset left off was not marked")
	}
	if !missingHyperVReset(`<domain><features><hyperv><reset state=" OFF "/></hyperv></features></domain>`) {
		t.Fatal("padded reset state off was not marked")
	}
	if !missingHyperVReset(`<domain><features><hyperv><reset/></hyperv></features></domain>`) {
		t.Fatal("reset without state on was not marked")
	}
	if !missingHyperVReset(`<domain><features><hyperv><reset state="yes"/></hyperv></features></domain>`) {
		t.Fatal("reset written as yes was not marked")
	}
	if missingHyperVReset(`<domain><features><apic state="off"/><hyperv><reset state="on"/><relaxed state="off"/><vapic state="off"/><spinlocks state="off"/><synic state="off"/><stimer state="off"/><vpindex state="off"/><tlbflush state="off"/><ipi state="off"/><frequencies state="off"/><vendor_id value=""/></hyperv></features></domain>`) {
		t.Fatal("reset on was marked despite ipi, frequencies, vendor id, and the other hyperv switches")
	}
	if missingHyperVReset(`<domain><features><hyperv><reset state="ON"/></hyperv></features></domain>`) {
		t.Fatal("uppercase reset on was marked")
	}
	if missingHyperVReset("<not") {
		t.Fatal("invalid XML was marked")
	}
	if missingHyperVReset("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingHyperVReset(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHyperVReset": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervreset", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开 Hyper-V 重置", "reset", "on", "不改特性", "data-tip", "处理器间中断", "退出到宿主机"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervreset", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "Hyper-V 重置已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
