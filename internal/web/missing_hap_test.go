package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingHAP(t *testing.T) {
	if !missingHAP(`<domain><features><acpi state="on"/></features></domain>`) {
		t.Fatal("features without hap were not marked")
	}
	if !missingHAP(`<domain><features><hap/></features></domain>`) {
		t.Fatal("hap without state was not marked")
	}
	if !missingHAP(`<domain><features><hap state="off"/></features></domain>`) {
		t.Fatal("hap off was not marked")
	}
	if !missingHAP(`<domain><features><hap state=" OFF "/></features></domain>`) {
		t.Fatal("padded hap off was not marked")
	}
	if !missingHAP(`<domain><features><ioapic driver="kvm"/><hap state="off"/></features><devices><iommu model="intel"/></devices></domain>`) {
		t.Fatal("iommu present with hap off was not marked")
	}
	if !missingHAP(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingHAP(`<domain></domain>`) {
		t.Fatal("missing features were not marked")
	}
	if missingHAP(`<domain><features><hap state="on"/></features></domain>`) {
		t.Fatal("hap on was marked")
	}
	if missingHAP(`<domain><features><apic/><hap state="ON"/></features></domain>`) {
		t.Fatal("uppercase hap on was marked")
	}
	if missingHAP(`<domain><features><hap state=" on "/></features></domain>`) {
		t.Fatal("padded hap on was marked")
	}
	if missingHAP("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if missingHAP("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHAP(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHAP": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghap", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开硬件辅助分页", "hap", "on", "不改特性", "data-tip", "嵌套页表", "没有 IOMMU"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghap", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已写成 on") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
