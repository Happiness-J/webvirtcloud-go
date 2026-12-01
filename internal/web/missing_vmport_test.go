package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestOpenVMPort(t *testing.T) {
	if !openVMPort(`<domain><features><acpi state="on"/><apic state="on"/><smm state="on"/></features></domain>`) {
		t.Fatal("features without vmport were not marked")
	}
	if !openVMPort(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !openVMPort(`<domain></domain>`) {
		t.Fatal("a definition without features was not marked")
	}
	if !openVMPort(`<domain><features><smm state="on"/><vmport state="on"/></features></domain>`) {
		t.Fatal("vmport left on was not marked")
	}
	if !openVMPort(`<domain><features><vmport state=" ON "/></features></domain>`) {
		t.Fatal("padded vmport state on was not marked")
	}
	if !openVMPort(`<domain><features><vmport/></features></domain>`) {
		t.Fatal("vmport without state off was not marked")
	}
	if openVMPort(`<domain><features><vmport state="off"/></features></domain>`) {
		t.Fatal("vmport off was marked")
	}
	if openVMPort(`<domain><features><vmport state="OFF"/><smm state="off"/></features></domain>`) {
		t.Fatal("uppercase vmport off was marked")
	}
	if openVMPort("<not") {
		t.Fatal("invalid XML was marked")
	}
	if openVMPort("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersOpenVMPort(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"OpenVMPort": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "openvmport", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有关闭虚拟机端口", "VMware", "不改特性", "data-tip", "SMM"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "openvmport", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "虚拟机端口已关闭") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
