package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestConsolesWithoutSourceMode(t *testing.T) {
	if consolesWithoutSourceMode(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a text console was marked")
	}
	if consolesWithoutSourceMode(`<domain><devices><console type="unix"></console></devices></domain>`) {
		t.Fatal("console without a source was marked")
	}
	if !consolesWithoutSourceMode(`<domain><devices><console type="unix"><source></source></console></devices></domain>`) {
		t.Fatal("source without a mode was not marked")
	}
	if !consolesWithoutSourceMode(`<domain><devices><console type="tcp"><source mode=""></source></console></devices></domain>`) {
		t.Fatal("blank mode was not marked")
	}
	if !consolesWithoutSourceMode(`<domain><devices><console type="unix"><source mode="  "></source></console></devices></domain>`) {
		t.Fatal("padded blank mode was not marked")
	}
	if !consolesWithoutSourceMode(`<domain><devices><console type="tcp"><source mode="client"></source></console></devices></domain>`) {
		t.Fatal("unknown mode was not marked")
	}
	for _, value := range []string{"bind", "connect", "server", " Server "} {
		if consolesWithoutSourceMode(`<domain><devices><console type="unix"><source mode="` + value + `"></source></console></devices></domain>`) {
			t.Fatalf("known mode %q was marked", value)
		}
	}
	if !consolesWithoutSourceMode(`<domain><devices><console type="unix"><source mode="bind"></source></console><console type="tcp"><source mode="other"></source></console></devices></domain>`) {
		t.Fatal("a second console with an invalid mode was not marked")
	}
	if consolesWithoutSourceMode("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if consolesWithoutSourceMode("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingConsoleSourceMode(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingConsoleSourceMode": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingconsolesourcemode", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文本控制台来源模式", "mode", "bind", "server", "不改控制台", "data-tip", "没有写明文本控制台目标类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingconsolesourcemode", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "来源模式已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
