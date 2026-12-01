package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingHyperVSynic(t *testing.T) {
	if !missingHyperVSynic(`<domain><features><acpi state="on"/><apic state="on"/><hyperv><relaxed state="on"/><vapic state="on"/></hyperv></features></domain>`) {
		t.Fatal("hyperv without synic was not marked")
	}
	if !missingHyperVSynic(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingHyperVSynic(`<domain></domain>`) {
		t.Fatal("a definition without features was not marked")
	}
	if !missingHyperVSynic(`<domain><features><hyperv></hyperv></features></domain>`) {
		t.Fatal("hyperv without synic was not marked")
	}
	if !missingHyperVSynic(`<domain><features><hyperv><synic state="off"/></hyperv></features></domain>`) {
		t.Fatal("synic left off was not marked")
	}
	if !missingHyperVSynic(`<domain><features><hyperv><synic state=" OFF "/></hyperv></features></domain>`) {
		t.Fatal("padded synic state off was not marked")
	}
	if !missingHyperVSynic(`<domain><features><hyperv><synic/></hyperv></features></domain>`) {
		t.Fatal("synic without state on was not marked")
	}
	if !missingHyperVSynic(`<domain><features><hyperv><synic state="yes"/></hyperv></features></domain>`) {
		t.Fatal("synic written as yes was not marked")
	}
	if missingHyperVSynic(`<domain><features><apic state="off"/><hyperv><synic state="on"/><relaxed state="off"/><vapic state="off"/><spinlocks state="off"/></hyperv></features></domain>`) {
		t.Fatal("synic on was marked despite relaxed, vapic, spinlocks, and apic")
	}
	if missingHyperVSynic(`<domain><features><hyperv><synic state="ON"/></hyperv></features></domain>`) {
		t.Fatal("uppercase synic on was marked")
	}
	if missingHyperVSynic("<not") {
		t.Fatal("invalid XML was marked")
	}
	if missingHyperVSynic("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingHyperVSynic(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHyperVSynic": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervsynic", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开 Hyper-V 同步时钟", "synic", "on", "不改特性", "data-tip", "自旋锁", "模拟"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervsynic", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "Hyper-V 同步时钟已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
