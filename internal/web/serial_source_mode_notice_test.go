package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestSerialsWithoutSourceMode(t *testing.T) {
	if serialsWithoutSourceMode(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a serial device was marked")
	}
	if serialsWithoutSourceMode(`<domain><devices><serial type="unix"></serial></devices></domain>`) {
		t.Fatal("serial without a source was marked")
	}
	if !serialsWithoutSourceMode(`<domain><devices><serial type="unix"><source></source></serial></devices></domain>`) {
		t.Fatal("source without a mode was not marked")
	}
	if !serialsWithoutSourceMode(`<domain><devices><serial type="tcp"><source mode=""></source></serial></devices></domain>`) {
		t.Fatal("blank mode was not marked")
	}
	if !serialsWithoutSourceMode(`<domain><devices><serial type="unix"><source mode="  "></source></serial></devices></domain>`) {
		t.Fatal("padded blank mode was not marked")
	}
	if !serialsWithoutSourceMode(`<domain><devices><serial type="tcp"><source mode="client"></source></serial></devices></domain>`) {
		t.Fatal("unknown mode was not marked")
	}
	for _, value := range []string{"bind", "connect", "server", " Server "} {
		if serialsWithoutSourceMode(`<domain><devices><serial type="unix"><source mode="` + value + `"></source></serial></devices></domain>`) {
			t.Fatalf("known mode %q was marked", value)
		}
	}
	if !serialsWithoutSourceMode(`<domain><devices><serial type="unix"><source mode="bind"></source></serial><serial type="tcp"><source mode="other"></source></serial></devices></domain>`) {
		t.Fatal("a second serial with an invalid mode was not marked")
	}
	if serialsWithoutSourceMode("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if serialsWithoutSourceMode("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingSerialSourceMode(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingSerialSourceMode": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingserialsourcemode", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明串口来源模式", "mode", "bind", "server", "不改串口", "data-tip", "没有写明串口类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingserialsourcemode", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "来源模式已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
