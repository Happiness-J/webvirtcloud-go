package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingHyperVTLBFlushDirect(t *testing.T) {
	if !missingHyperVTLBFlushDirect(`<domain><features><acpi state="on"/><apic state="on"/><hyperv><tlbflush state="on"/></hyperv></features></domain>`) {
		t.Fatal("tlbflush without direct was not marked")
	}
	if !missingHyperVTLBFlushDirect(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingHyperVTLBFlushDirect(`<domain></domain>`) {
		t.Fatal("a definition without features was not marked")
	}
	if !missingHyperVTLBFlushDirect(`<domain><features><hyperv></hyperv></features></domain>`) {
		t.Fatal("hyperv without tlbflush was not marked")
	}
	if !missingHyperVTLBFlushDirect(`<domain><features><hyperv><tlbflush state="on" direct="off"/></hyperv></features></domain>`) {
		t.Fatal("tlbflush direct left off was not marked")
	}
	if !missingHyperVTLBFlushDirect(`<domain><features><hyperv><tlbflush state="off" direct=" OFF "/></hyperv></features></domain>`) {
		t.Fatal("padded tlbflush direct off was not marked")
	}
	if !missingHyperVTLBFlushDirect(`<domain><features><hyperv><tlbflush state="on"/></hyperv></features></domain>`) {
		t.Fatal("tlbflush without direct on was not marked")
	}
	if !missingHyperVTLBFlushDirect(`<domain><features><hyperv><tlbflush state="on" direct="yes"/></hyperv></features></domain>`) {
		t.Fatal("tlbflush direct written as yes was not marked")
	}
	if missingHyperVTLBFlushDirect(`<domain><features><apic state="off"/><hyperv><tlbflush state="off" direct="on"/><vapic state="off"/><relaxed state="off"/></hyperv></features></domain>`) {
		t.Fatal("tlbflush direct on was marked despite tlbflush state and vapic")
	}
	if missingHyperVTLBFlushDirect(`<domain><features><hyperv><tlbflush state="off" direct="ON"/></hyperv></features></domain>`) {
		t.Fatal("uppercase tlbflush direct on was marked")
	}
	if missingHyperVTLBFlushDirect("<not") {
		t.Fatal("invalid XML was marked")
	}
	if missingHyperVTLBFlushDirect("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingHyperVTLBFlushDirect(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHyperVTLBFlushDirect": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervtlbflushdirect", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"Hyper-V 页表刷新没有直接模式", "direct", "on", "不改特性", "data-tip", "超级调用", "刷新缓存"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervtlbflushdirect", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "Hyper-V 页表刷新直接模式已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
