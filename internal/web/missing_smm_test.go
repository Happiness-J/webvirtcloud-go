package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingSMM(t *testing.T) {
	if !missingSMM(`<domain><features><acpi state="on"/><apic state="on"/></features></domain>`) {
		t.Fatal("features without smm were not marked")
	}
	if !missingSMM(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingSMM(`<domain></domain>`) {
		t.Fatal("a definition without features was not marked")
	}
	if !missingSMM(`<domain><os><loader secure="yes">/usr/share/OVMF/OVMF_CODE.secboot.fd</loader></os><features><acpi state="on"/></features></domain>`) {
		t.Fatal("secure boot without smm was not marked")
	}
	if !missingSMM(`<domain><features><smm state="off"/><acpi state="on"/></features></domain>`) {
		t.Fatal("smm state off was not marked")
	}
	if !missingSMM(`<domain><features><smm state=" OFF "/></features></domain>`) {
		t.Fatal("padded smm state off was not marked")
	}
	if !missingSMM(`<domain><features><smm/></features></domain>`) {
		t.Fatal("smm without state on was not marked")
	}
	if missingSMM(`<domain><features><smm state="on"/></features></domain>`) {
		t.Fatal("smm on was marked")
	}
	if missingSMM(`<domain><features><smm state="ON"/><acpi state="off"/></features></domain>`) {
		t.Fatal("uppercase smm on was marked")
	}
	if missingSMM("<not") {
		t.Fatal("invalid XML was marked")
	}
	if missingSMM("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingSMM(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingSMM": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsmm", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开 SMM", "系统管理模式", "不改特性", "data-tip", "安全启动"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsmm", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "SMM 已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
