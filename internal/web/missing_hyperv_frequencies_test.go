package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingHyperVFrequencies(t *testing.T) {
	if !missingHyperVFrequencies(`<domain><features><acpi state="on"/><apic state="on"/><hyperv><relaxed state="on"/><vapic state="on"/><synic state="on"/><tlbflush state="on"/></hyperv></features></domain>`) {
		t.Fatal("hyperv without frequencies was not marked")
	}
	if !missingHyperVFrequencies(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingHyperVFrequencies(`<domain></domain>`) {
		t.Fatal("a definition without features was not marked")
	}
	if !missingHyperVFrequencies(`<domain><features><hyperv></hyperv></features></domain>`) {
		t.Fatal("hyperv without frequencies was not marked")
	}
	if !missingHyperVFrequencies(`<domain><features><hyperv><frequencies state="off"/></hyperv></features></domain>`) {
		t.Fatal("frequencies left off was not marked")
	}
	if !missingHyperVFrequencies(`<domain><features><hyperv><frequencies state=" OFF "/></hyperv></features></domain>`) {
		t.Fatal("padded frequencies state off was not marked")
	}
	if !missingHyperVFrequencies(`<domain><features><hyperv><frequencies/></hyperv></features></domain>`) {
		t.Fatal("frequencies without state on was not marked")
	}
	if !missingHyperVFrequencies(`<domain><features><hyperv><frequencies state="yes"/></hyperv></features></domain>`) {
		t.Fatal("frequencies written as yes was not marked")
	}
	if missingHyperVFrequencies(`<domain><features><apic state="off"/><hyperv><frequencies state="on"/><relaxed state="off"/><vapic state="off"/><spinlocks state="off"/><synic state="off"/><stimer state="off"/><vpindex state="off"/><tlbflush state="off"/><ipi state="off"/></hyperv></features><clock><timer name="hypervclock" present="no"/></clock><cpu mode="host-model" check="partial" migratable="on"><feature policy="disable" name="hypervisor"/></cpu></domain>`) {
		t.Fatal("frequencies on was marked despite hypervclock, stimer, synic, ipi, and cpu mode")
	}
	if missingHyperVFrequencies(`<domain><features><hyperv><frequencies state="ON"/></hyperv></features></domain>`) {
		t.Fatal("uppercase frequencies on was marked")
	}
	if missingHyperVFrequencies("<not") {
		t.Fatal("invalid XML was marked")
	}
	if missingHyperVFrequencies("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingHyperVFrequencies(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHyperVFrequencies": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervfrequencies", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开 Hyper-V 时钟频率", "frequencies", "on", "不改特性", "data-tip", "hypervclock", "自己探测"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervfrequencies", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "Hyper-V 时钟频率已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
