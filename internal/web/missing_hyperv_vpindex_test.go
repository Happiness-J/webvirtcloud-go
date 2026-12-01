package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingHyperVVPIndex(t *testing.T) {
	if !missingHyperVVPIndex(`<domain><features><acpi state="on"/><apic state="on"/><hyperv><relaxed state="on"/><vapic state="on"/><synic state="on"/></hyperv></features></domain>`) {
		t.Fatal("hyperv without vpindex was not marked")
	}
	if !missingHyperVVPIndex(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingHyperVVPIndex(`<domain></domain>`) {
		t.Fatal("a definition without features was not marked")
	}
	if !missingHyperVVPIndex(`<domain><features><hyperv></hyperv></features></domain>`) {
		t.Fatal("hyperv without vpindex was not marked")
	}
	if !missingHyperVVPIndex(`<domain><features><hyperv><vpindex state="off"/></hyperv></features></domain>`) {
		t.Fatal("vpindex left off was not marked")
	}
	if !missingHyperVVPIndex(`<domain><features><hyperv><vpindex state=" OFF "/></hyperv></features></domain>`) {
		t.Fatal("padded vpindex state off was not marked")
	}
	if !missingHyperVVPIndex(`<domain><features><hyperv><vpindex/></hyperv></features></domain>`) {
		t.Fatal("vpindex without state on was not marked")
	}
	if !missingHyperVVPIndex(`<domain><features><hyperv><vpindex state="yes"/></hyperv></features></domain>`) {
		t.Fatal("vpindex written as yes was not marked")
	}
	if missingHyperVVPIndex(`<domain><features><apic state="off"/><hyperv><vpindex state="on"/><relaxed state="off"/><vapic state="off"/><spinlocks state="off"/><synic state="off"/><stimer state="off"/></hyperv></features><clock offset="utc"><timer name="hypervclock" present="no"/></clock></domain>`) {
		t.Fatal("vpindex on was marked despite synic, stimer, relaxed, vapic, spinlocks, and hypervclock")
	}
	if missingHyperVVPIndex(`<domain><features><hyperv><vpindex state="ON"/></hyperv></features></domain>`) {
		t.Fatal("uppercase vpindex on was marked")
	}
	if missingHyperVVPIndex("<not") {
		t.Fatal("invalid XML was marked")
	}
	if missingHyperVVPIndex("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingHyperVVPIndex(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHyperVVPIndex": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervvpindex", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开 Hyper-V 处理器编号", "vpindex", "on", "不改特性", "data-tip", "同步时钟", "vCPU", "虚拟中断"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervvpindex", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "Hyper-V 处理器编号已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
