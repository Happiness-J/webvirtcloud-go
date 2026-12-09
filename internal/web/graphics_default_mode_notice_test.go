package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutDefaultMode(t *testing.T) {
	if graphicsWithoutDefaultMode(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutDefaultMode(`<domain><devices><graphics type="spice" powerControl="maybe"></graphics></devices></domain>`) {
		t.Fatal("omitted default mode was marked")
	}
	if !graphicsWithoutDefaultMode(`<domain><devices><graphics type="spice" defaultMode=""></graphics></devices></domain>`) {
		t.Fatal("blank default mode was not marked")
	}
	if !graphicsWithoutDefaultMode(`<domain><devices><graphics type="spice" defaultMode="  "></graphics></devices></domain>`) {
		t.Fatal("padded blank default mode was not marked")
	}
	for _, value := range []string{"auto", "tls", "maybe"} {
		if !graphicsWithoutDefaultMode(`<domain><devices><graphics type="spice" powerControl="yes" defaultMode="` + value + `"></graphics></devices></domain>`) {
			t.Fatalf("default mode %q was not marked", value)
		}
	}
	for _, value := range []string{"any", "secure", "insecure", " Any ", "SECURE", "Insecure"} {
		if graphicsWithoutDefaultMode(`<domain><devices><graphics type="spice" defaultMode="` + value + `"></graphics></devices></domain>`) {
			t.Fatalf("known default mode %q was marked", value)
		}
	}
	if !graphicsWithoutDefaultMode(`<domain><devices><graphics type="vnc" defaultMode="secure"></graphics><graphics type="spice" defaultMode="maybe"></graphics></devices></domain>`) {
		t.Fatal("a second console with an invalid default mode was not marked")
	}
	if graphicsWithoutDefaultMode("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if graphicsWithoutDefaultMode("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingGraphicsDefaultMode(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsDefaultMode": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsdefaultmode", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台默认通道", "defaultMode", "any", "secure", "insecure", "不改控制台", "data-tip", "没有写明图形控制台电源控制"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsdefaultmode", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "默认通道已写成 any、secure 或 insecure") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
