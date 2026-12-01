package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingHyperVSpinlocks(t *testing.T) {
	if !missingHyperVSpinlocks(`<domain><features><acpi state="on"/><apic state="on"/><hyperv><relaxed state="on"/><vapic state="on"/></hyperv></features></domain>`) {
		t.Fatal("hyperv without spinlocks was not marked")
	}
	if !missingHyperVSpinlocks(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingHyperVSpinlocks(`<domain></domain>`) {
		t.Fatal("a definition without features was not marked")
	}
	if !missingHyperVSpinlocks(`<domain><features><hyperv></hyperv></features></domain>`) {
		t.Fatal("hyperv without spinlocks was not marked")
	}
	if !missingHyperVSpinlocks(`<domain><features><hyperv><spinlocks state="off"/></hyperv></features></domain>`) {
		t.Fatal("spinlocks left off was not marked")
	}
	if !missingHyperVSpinlocks(`<domain><features><hyperv><spinlocks state=" OFF "/></hyperv></features></domain>`) {
		t.Fatal("padded spinlocks state off was not marked")
	}
	if !missingHyperVSpinlocks(`<domain><features><hyperv><spinlocks/></hyperv></features></domain>`) {
		t.Fatal("spinlocks without state on was not marked")
	}
	if !missingHyperVSpinlocks(`<domain><features><hyperv><spinlocks state="yes"/></hyperv></features></domain>`) {
		t.Fatal("spinlocks written as yes was not marked")
	}
	if missingHyperVSpinlocks(`<domain><features><apic state="off"/><hyperv><spinlocks state="on"/><relaxed state="off"/><vapic state="off"/></hyperv></features></domain>`) {
		t.Fatal("spinlocks on was marked despite relaxed, vapic, and apic")
	}
	if missingHyperVSpinlocks(`<domain><features><hyperv><spinlocks state="ON"/></hyperv></features></domain>`) {
		t.Fatal("uppercase spinlocks on was marked")
	}
	if missingHyperVSpinlocks("<not") {
		t.Fatal("invalid XML was marked")
	}
	if missingHyperVSpinlocks("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingHyperVSpinlocks(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHyperVSpinlocks": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervspinlocks", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开 Hyper-V 自旋锁", "spinlocks", "on", "不改特性", "data-tip", "放松计时", "虚拟中断"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervspinlocks", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "Hyper-V 自旋锁已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
