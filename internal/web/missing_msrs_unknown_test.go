package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingMSRsUnknown(t *testing.T) {
	if !missingMSRsUnknown(`<domain><features><acpi state="on"/></features></domain>`) {
		t.Fatal("features without msrs were not marked")
	}
	if !missingMSRsUnknown(`<domain><features><msrs/></features></domain>`) {
		t.Fatal("msrs without unknown was not marked")
	}
	if !missingMSRsUnknown(`<domain><features><msrs unknown="ignore"/></features></domain>`) {
		t.Fatal("msrs unknown ignore was not marked")
	}
	if !missingMSRsUnknown(`<domain><features><msrs unknown=" IGNORE "/></features></domain>`) {
		t.Fatal("padded msrs unknown ignore was not marked")
	}
	if !missingMSRsUnknown(`<domain><features><vmcoreinfo state="on"/><msrs unknown="off"/></features></domain>`) {
		t.Fatal("vmcoreinfo on with msrs unknown off was not marked")
	}
	if !missingMSRsUnknown(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingMSRsUnknown(`<domain></domain>`) {
		t.Fatal("missing features were not marked")
	}
	if missingMSRsUnknown(`<domain><features><msrs unknown="fault"/></features></domain>`) {
		t.Fatal("msrs unknown fault was marked")
	}
	if missingMSRsUnknown(`<domain><features><acpi state="off"/><msrs unknown="FAULT"/><vmcoreinfo state="off"/></features></domain>`) {
		t.Fatal("uppercase msrs unknown fault was marked")
	}
	if missingMSRsUnknown(`<domain><features><msrs unknown=" fault "/></features></domain>`) {
		t.Fatal("padded msrs unknown fault was marked")
	}
	if missingMSRsUnknown("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if missingMSRsUnknown("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingMSRsUnknown(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMSRsUnknown": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmsrsunknown", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明未知 MSR 策略", "msrs", "unknown", "fault", "不改特性", "data-tip", "默认", "崩溃信息"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmsrsunknown", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已写成 fault") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
