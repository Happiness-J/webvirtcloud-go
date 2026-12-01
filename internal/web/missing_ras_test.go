package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingRAS(t *testing.T) {
	if !missingRAS(`<domain><features><acpi state="on"/></features></domain>`) {
		t.Fatal("features without ras were not marked")
	}
	if !missingRAS(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingRAS(`<domain></domain>`) {
		t.Fatal("missing features were not marked")
	}
	if !missingRAS(`<domain><features><ras/></features></domain>`) {
		t.Fatal("ras without state was not marked")
	}
	if !missingRAS(`<domain><features><ras state=""/></features></domain>`) {
		t.Fatal("blank ras state was not marked")
	}
	if !missingRAS(`<domain><features><ras state=" off "/></features></domain>`) {
		t.Fatal("padded ras off was not marked")
	}
	if !missingRAS(`<domain><features><ras state="enabled"/></features></domain>`) {
		t.Fatal("ras written as enabled was not marked")
	}
	if !missingRAS(`<domain><features><acpi state="on"/><apic state="on"/><vmcoreinfo state="on"/></features></domain>`) {
		t.Fatal("acpi apic and vmcoreinfo without ras were not marked")
	}
	if missingRAS(`<domain><features><ras state="on"/></features></domain>`) {
		t.Fatal("ras on was marked")
	}
	if missingRAS(`<domain><features><ras state=" ON "/></features></domain>`) {
		t.Fatal("padded uppercase ras on was marked")
	}
	if missingRAS("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if missingRAS("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingRAS(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRAS": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingras", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开可靠性服务", "ras", "on", "不改特性", "data-tip", "硬件错误", "没有打开崩溃信息"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingras", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "可靠性服务已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
