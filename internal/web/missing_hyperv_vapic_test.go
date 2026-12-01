package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingHyperVVapic(t *testing.T) {
	if !missingHyperVVapic(`<domain><features><acpi state="on"/><apic state="on"/><hyperv><relaxed state="on"/><spinlocks state="on"/></hyperv></features></domain>`) {
		t.Fatal("hyperv without vapic was not marked")
	}
	if !missingHyperVVapic(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingHyperVVapic(`<domain></domain>`) {
		t.Fatal("a definition without features was not marked")
	}
	if !missingHyperVVapic(`<domain><features><hyperv></hyperv></features></domain>`) {
		t.Fatal("hyperv without vapic was not marked")
	}
	if !missingHyperVVapic(`<domain><features><hyperv><vapic state="off"/></hyperv></features></domain>`) {
		t.Fatal("vapic left off was not marked")
	}
	if !missingHyperVVapic(`<domain><features><hyperv><vapic state=" OFF "/></hyperv></features></domain>`) {
		t.Fatal("padded vapic state off was not marked")
	}
	if !missingHyperVVapic(`<domain><features><hyperv><vapic/></hyperv></features></domain>`) {
		t.Fatal("vapic without state on was not marked")
	}
	if !missingHyperVVapic(`<domain><features><hyperv><vapic state="yes"/></hyperv></features></domain>`) {
		t.Fatal("vapic written as yes was not marked")
	}
	if missingHyperVVapic(`<domain><features><apic state="off"/><hyperv><vapic state="on"/><relaxed state="off"/><spinlocks state="off"/></hyperv></features></domain>`) {
		t.Fatal("vapic on was marked despite relaxed, spinlocks, and apic")
	}
	if missingHyperVVapic(`<domain><features><hyperv><vapic state="ON"/></hyperv></features></domain>`) {
		t.Fatal("uppercase vapic on was marked")
	}
	if missingHyperVVapic("<not") {
		t.Fatal("invalid XML was marked")
	}
	if missingHyperVVapic("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingHyperVVapic(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHyperVVapic": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervvapic", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开 Hyper-V 虚拟中断", "vapic", "on", "不改特性", "data-tip", "APIC", "放松计时", "自旋锁"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervvapic", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "Hyper-V 虚拟中断已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
