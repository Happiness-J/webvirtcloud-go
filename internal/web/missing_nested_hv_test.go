package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingNestedHV(t *testing.T) {
	if !missingNestedHV(`<domain><features><acpi state="on"/></features></domain>`) {
		t.Fatal("features without nested-hv was not marked")
	}
	if !missingNestedHV(`<domain></domain>`) {
		t.Fatal("domain without features was not marked")
	}
	if !missingNestedHV(`<domain><features><nested-hv state="off"/></features></domain>`) {
		t.Fatal("nested-hv left off was not marked")
	}
	if !missingNestedHV(`<domain><features><nested-hv state=" OFF "/></features></domain>`) {
		t.Fatal("padded nested-hv state off was not marked")
	}
	if !missingNestedHV(`<domain><features><nested-hv/></features></domain>`) {
		t.Fatal("nested-hv without state on was not marked")
	}
	if !missingNestedHV(`<domain><features><nested-hv state="yes"/></features></domain>`) {
		t.Fatal("nested-hv written as yes was not marked")
	}
	if !missingNestedHV(`<domain><features><hyperv><evmcs state="on"/></hyperv><hap state="on"/></features></domain>`) {
		t.Fatal("hyperv evmcs and hap without nested-hv was not marked")
	}
	if missingNestedHV(`<domain><features><nested-hv state="on"/><hyperv><evmcs state="off"/></hyperv><hap state="off"/></features></domain>`) {
		t.Fatal("nested-hv on was marked despite hyperv evmcs and hap")
	}
	if missingNestedHV(`<domain><features><nested-hv state="ON"/></features></domain>`) {
		t.Fatal("uppercase nested-hv on was marked")
	}
	if missingNestedHV(`<domain><features><nested-hv state=" on "/></features></domain>`) {
		t.Fatal("padded nested-hv on was marked")
	}
	if missingNestedHV("<not") {
		t.Fatal("invalid XML was marked")
	}
	if missingNestedHV("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingNestedHV(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingNestedHV": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnestedhv", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开嵌套虚拟化", "nested-hv", "on", "不改特性", "data-tip", "Hyper-V", "客户机"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnestedhv", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "嵌套虚拟化已写成 on") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
