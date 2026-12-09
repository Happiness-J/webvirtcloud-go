package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutCompression(t *testing.T) {
	if graphicsWithoutCompression(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutCompression(`<domain><devices><graphics type="vnc"></graphics></devices></domain>`) {
		t.Fatal("omitted compression was marked")
	}
	if !graphicsWithoutCompression(`<domain><devices><graphics type="spice" compression=""></graphics></devices></domain>`) {
		t.Fatal("blank compression was not marked")
	}
	if !graphicsWithoutCompression(`<domain><devices><graphics type="vnc" compression="  "></graphics></devices></domain>`) {
		t.Fatal("padded blank compression was not marked")
	}
	for _, value := range []string{"on", "zlib", "maybe"} {
		if !graphicsWithoutCompression(`<domain><devices><graphics type="spice" compression="` + value + `"></graphics></devices></domain>`) {
			t.Fatalf("compression %q was not marked", value)
		}
	}
	for _, value := range []string{"auto", "never", "always", "off", " Auto "} {
		if graphicsWithoutCompression(`<domain><devices><graphics type="vnc" compression="` + value + `"></graphics></devices></domain>`) {
			t.Fatalf("known compression %q was marked", value)
		}
	}
	if !graphicsWithoutCompression(`<domain><devices><graphics type="vnc" compression="auto"></graphics><graphics type="spice" compression="other"></graphics></devices></domain>`) {
		t.Fatal("a second console with an invalid compression was not marked")
	}
	if graphicsWithoutCompression("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if graphicsWithoutCompression("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingGraphicsCompression(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsCompression": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicscompression", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台压缩", "compression", "auto", "off", "不改控制台", "data-tip", "没有写明图形控制台类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicscompression", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "压缩方式已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
