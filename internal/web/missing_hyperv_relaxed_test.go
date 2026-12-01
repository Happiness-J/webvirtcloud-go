package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingHyperVRelaxed(t *testing.T) {
	if !missingHyperVRelaxed(`<domain><features><acpi state="on"/><hyperv><vapic state="on"/><spinlocks state="on"/></hyperv></features></domain>`) {
		t.Fatal("hyperv without relaxed was not marked")
	}
	if !missingHyperVRelaxed(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingHyperVRelaxed(`<domain></domain>`) {
		t.Fatal("a definition without features was not marked")
	}
	if !missingHyperVRelaxed(`<domain><features><hyperv></hyperv></features></domain>`) {
		t.Fatal("hyperv without relaxed was not marked")
	}
	if !missingHyperVRelaxed(`<domain><features><hyperv><relaxed state="off"/></hyperv></features></domain>`) {
		t.Fatal("relaxed left off was not marked")
	}
	if !missingHyperVRelaxed(`<domain><features><hyperv><relaxed state=" OFF "/></hyperv></features></domain>`) {
		t.Fatal("padded relaxed state off was not marked")
	}
	if !missingHyperVRelaxed(`<domain><features><hyperv><relaxed/></hyperv></features></domain>`) {
		t.Fatal("relaxed without state on was not marked")
	}
	if !missingHyperVRelaxed(`<domain><features><hyperv><relaxed state="yes"/></hyperv></features></domain>`) {
		t.Fatal("relaxed written as yes was not marked")
	}
	if missingHyperVRelaxed(`<domain><features><hyperv><relaxed state="on"/><vapic state="off"/><spinlocks state="off"/></hyperv></features><clock><timer name="hypervclock" present="no"/></clock></domain>`) {
		t.Fatal("relaxed on was marked despite vapic, spinlocks, and hypervclock")
	}
	if missingHyperVRelaxed(`<domain><features><hyperv><relaxed state="ON"/></hyperv></features></domain>`) {
		t.Fatal("uppercase relaxed on was marked")
	}
	if missingHyperVRelaxed("<not") {
		t.Fatal("invalid XML was marked")
	}
	if missingHyperVRelaxed("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingHyperVRelaxed(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHyperVRelaxed": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervrelaxed", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开 Hyper-V 放松计时", "relaxed", "on", "不改特性", "data-tip", "Hyper-V 时钟", "vapic", "自旋锁"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervrelaxed", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "Hyper-V 放松计时已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
