package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutFullscreen(t *testing.T) {
	if graphicsWithoutFullscreen(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutFullscreen(`<domain><devices><graphics type="sdl"></graphics></devices></domain>`) {
		t.Fatal("graphics without a fullscreen attribute was marked")
	}
	if graphicsWithoutFullscreen(`<domain><devices><graphics type="sdl" display=""></graphics></devices></domain>`) {
		t.Fatal("a blank display was treated as a blank fullscreen switch")
	}
	if !graphicsWithoutFullscreen(`<domain><devices><graphics type="sdl" fullscreen=""></graphics></devices></domain>`) {
		t.Fatal("blank fullscreen was not marked")
	}
	if !graphicsWithoutFullscreen(`<domain><devices><graphics type="sdl" fullscreen="  "></graphics></devices></domain>`) {
		t.Fatal("padded blank fullscreen was not marked")
	}
	if !graphicsWithoutFullscreen(`<domain><devices><graphics type="sdl" fullscreen="maybe"></graphics></devices></domain>`) {
		t.Fatal("fullscreen other than yes or no was not marked")
	}
	if graphicsWithoutFullscreen(`<domain><devices><graphics type="sdl" fullscreen="yes"></graphics></devices></domain>`) {
		t.Fatal("fullscreen yes was marked")
	}
	if graphicsWithoutFullscreen(`<domain><devices><graphics type="sdl" fullscreen="NO"></graphics></devices></domain>`) {
		t.Fatal("fullscreen no was marked")
	}
	if !graphicsWithoutFullscreen(`<domain><devices><graphics type="vnc" fullscreen="yes"></graphics><graphics type="sdl" fullscreen="on"></graphics></devices></domain>`) {
		t.Fatal("a second console with an invalid fullscreen was not marked")
	}
	if graphicsWithoutFullscreen("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if graphicsWithoutFullscreen("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingGraphicsFullscreen(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsFullscreen": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsfullscreen", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台全屏", "fullscreen", "不改控制台", "data-tip", "没有写明图形控制台显示"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsfullscreen", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "全屏已写成 yes 或 no") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
