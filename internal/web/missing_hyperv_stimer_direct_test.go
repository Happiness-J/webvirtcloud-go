package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingHyperVStimerDirect(t *testing.T) {
	if !missingHyperVStimerDirect(`<domain><features><acpi state="on"/><apic state="on"/><hyperv><stimer state="on"/></hyperv></features></domain>`) {
		t.Fatal("stimer without direct was not marked")
	}
	if !missingHyperVStimerDirect(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingHyperVStimerDirect(`<domain></domain>`) {
		t.Fatal("a definition without features was not marked")
	}
	if !missingHyperVStimerDirect(`<domain><features><hyperv></hyperv></features></domain>`) {
		t.Fatal("hyperv without stimer was not marked")
	}
	if !missingHyperVStimerDirect(`<domain><features><hyperv><stimer state="on" direct="off"/></hyperv></features></domain>`) {
		t.Fatal("stimer direct left off was not marked")
	}
	if !missingHyperVStimerDirect(`<domain><features><hyperv><stimer state="off" direct=" OFF "/></hyperv></features></domain>`) {
		t.Fatal("padded stimer direct off was not marked")
	}
	if !missingHyperVStimerDirect(`<domain><features><hyperv><stimer state="on"/></hyperv></features></domain>`) {
		t.Fatal("stimer without direct on was not marked")
	}
	if !missingHyperVStimerDirect(`<domain><features><hyperv><stimer state="on" direct="yes"/></hyperv></features></domain>`) {
		t.Fatal("stimer direct written as yes was not marked")
	}
	if missingHyperVStimerDirect(`<domain><features><apic state="off"/><hyperv><stimer state="off" direct="on"/><synic state="off"/><relaxed state="off"/></hyperv></features><clock offset="utc"><timer name="hypervclock" present="no"/></clock></domain>`) {
		t.Fatal("stimer direct on was marked despite stimer state, synic, and hypervclock")
	}
	if missingHyperVStimerDirect(`<domain><features><hyperv><stimer state="off" direct="ON"/></hyperv></features></domain>`) {
		t.Fatal("uppercase stimer direct on was marked")
	}
	if missingHyperVStimerDirect("<not") {
		t.Fatal("invalid XML was marked")
	}
	if missingHyperVStimerDirect("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingHyperVStimerDirect(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHyperVStimerDirect": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervstimerdirect", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"Hyper-V 时钟定时器没有直接模式", "direct", "on", "不改特性", "data-tip", "合成中断", "时钟定时器"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervstimerdirect", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "Hyper-V 时钟定时器直接模式已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
