package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingSMMTSEG(t *testing.T) {
	if !missingSMMTSEG(`<domain><features><smm state="on"/></features></domain>`) {
		t.Fatal("smm on without tseg was not marked")
	}
	if !missingSMMTSEG(`<domain><features><smm state="ON" tseg=""/></features></domain>`) {
		t.Fatal("uppercase smm on with blank tseg was not marked")
	}
	if !missingSMMTSEG(`<domain><features><smm state=" on " tseg="  "/></features></domain>`) {
		t.Fatal("padded smm on with blank tseg was not marked")
	}
	if !missingSMMTSEG(`<domain><features><acpi state="on"/><smm state="on"/></features></domain>`) {
		t.Fatal("acpi on with smm missing tseg was not marked")
	}
	if missingSMMTSEG(`<domain><features><smm state="on" tseg="48"/></features></domain>`) {
		t.Fatal("smm on with tseg was marked")
	}
	if missingSMMTSEG(`<domain><features><smm state="ON" tseg=" 48 "/></features></domain>`) {
		t.Fatal("padded tseg was marked")
	}
	if missingSMMTSEG(`<domain><features><smm state="off"/></features></domain>`) {
		t.Fatal("smm off without tseg was marked")
	}
	if missingSMMTSEG(`<domain><features><smm state="off" tseg=""/></features></domain>`) {
		t.Fatal("smm off with blank tseg was marked")
	}
	if missingSMMTSEG(`<domain><features><smm/></features></domain>`) {
		t.Fatal("smm without state on was marked")
	}
	if missingSMMTSEG(`<domain><features><acpi state="on"/></features></domain>`) {
		t.Fatal("features without smm were marked")
	}
	if missingSMMTSEG(`<domain><features></features></domain>`) {
		t.Fatal("empty features were marked")
	}
	if missingSMMTSEG(`<domain></domain>`) {
		t.Fatal("missing features were marked")
	}
	if missingSMMTSEG("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if missingSMMTSEG("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingSMMTSEG(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingSMMTSEG": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsmmtseg", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 SMM 内存段", "tseg", "on", "不改特性", "data-tip", "默认", "内存段"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsmmtseg", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "内存段已写明") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
