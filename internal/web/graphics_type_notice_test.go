package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutType(t *testing.T) {
	if graphicsWithoutType(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if !graphicsWithoutType(`<domain><devices><graphics port="5900" listen="127.0.0.1"></graphics></devices></domain>`) {
		t.Fatal("graphics without a type was not marked")
	}
	if !graphicsWithoutType(`<domain><devices><graphics type="other"></graphics></devices></domain>`) {
		t.Fatal("unknown type was not marked")
	}
	for _, kind := range []string{"vnc", "spice", "rdp", "sdl", "desktop", "dbus", "egl-headless"} {
		if graphicsWithoutType(`<domain><devices><graphics type="` + kind + `" listen="127.0.0.1" passwd="secret"></graphics></devices></domain>`) {
			t.Fatalf("%s was marked", kind)
		}
	}
	if !graphicsWithoutType(`<domain><devices><graphics type="vnc"></graphics><graphics></graphics></devices></domain>`) {
		t.Fatal("one graphics device without a type was not marked")
	}
	if graphicsWithoutType("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if graphicsWithoutType("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingGraphicsType(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsType": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicstype", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台类型", "graphics", "type", "不改控制台", "data-tip", "控制台暴露"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicstype", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有图形控制台") {
		t.Fatal("empty data rendered the missing notice")
	}
}
