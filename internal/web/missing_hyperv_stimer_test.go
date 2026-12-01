package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingHyperVStimer(t *testing.T) {
	if !missingHyperVStimer(`<domain><features><acpi state="on"/><apic state="on"/><hyperv><relaxed state="on"/><vapic state="on"/></hyperv></features></domain>`) {
		t.Fatal("hyperv without stimer was not marked")
	}
	if !missingHyperVStimer(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingHyperVStimer(`<domain></domain>`) {
		t.Fatal("a definition without features was not marked")
	}
	if !missingHyperVStimer(`<domain><features><hyperv></hyperv></features></domain>`) {
		t.Fatal("hyperv without stimer was not marked")
	}
	if !missingHyperVStimer(`<domain><features><hyperv><stimer state="off"/></hyperv></features></domain>`) {
		t.Fatal("stimer left off was not marked")
	}
	if !missingHyperVStimer(`<domain><features><hyperv><stimer state=" OFF "/></hyperv></features></domain>`) {
		t.Fatal("padded stimer state off was not marked")
	}
	if !missingHyperVStimer(`<domain><features><hyperv><stimer/></hyperv></features></domain>`) {
		t.Fatal("stimer without state on was not marked")
	}
	if !missingHyperVStimer(`<domain><features><hyperv><stimer state="yes"/></hyperv></features></domain>`) {
		t.Fatal("stimer written as yes was not marked")
	}
	if missingHyperVStimer(`<domain><features><apic state="off"/><hyperv><stimer state="on"/><relaxed state="off"/><vapic state="off"/><spinlocks state="off"/><synic state="off"/></hyperv></features><clock offset="utc"><timer name="hypervclock" present="no"/></clock></domain>`) {
		t.Fatal("stimer on was marked despite synic, relaxed, vapic, spinlocks, and hypervclock")
	}
	if missingHyperVStimer(`<domain><features><hyperv><stimer state="ON"/></hyperv></features></domain>`) {
		t.Fatal("uppercase stimer on was marked")
	}
	if missingHyperVStimer("<not") {
		t.Fatal("invalid XML was marked")
	}
	if missingHyperVStimer("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingHyperVStimer(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHyperVStimer": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervstimer", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开 Hyper-V 时钟定时器", "stimer", "on", "不改特性", "data-tip", "同步时钟", "周期性", "hypervclock"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervstimer", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "Hyper-V 时钟定时器已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
