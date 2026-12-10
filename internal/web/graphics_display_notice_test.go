package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutDisplay(t *testing.T) {
	if graphicsWithoutDisplay(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutDisplay(`<domain><devices><graphics type="sdl"></graphics></devices></domain>`) {
		t.Fatal("graphics without a display attribute was marked")
	}
	if graphicsWithoutDisplay(`<domain><devices><graphics type="dbus" p2p=""></graphics></devices></domain>`) {
		t.Fatal("a blank peer-to-peer switch was treated as a blank display")
	}
	if !graphicsWithoutDisplay(`<domain><devices><graphics type="sdl" display=""></graphics></devices></domain>`) {
		t.Fatal("blank display was not marked")
	}
	if !graphicsWithoutDisplay(`<domain><devices><graphics type="sdl" display="  "></graphics></devices></domain>`) {
		t.Fatal("padded blank display was not marked")
	}
	if graphicsWithoutDisplay(`<domain><devices><graphics type="sdl" display=":0.0"></graphics></devices></domain>`) {
		t.Fatal("named display was marked")
	}
	if !graphicsWithoutDisplay(`<domain><devices><graphics type="vnc" display=":0.0"></graphics><graphics type="desktop" display=""></graphics></devices></domain>`) {
		t.Fatal("a second console with a blank display was not marked")
	}
	if graphicsWithoutDisplay("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if graphicsWithoutDisplay("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingGraphicsDisplay(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsDisplay": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsdisplay", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台显示", "display", "不改控制台", "data-tip", "没有写明图形控制台点对点"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsdisplay", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "显示已填写") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
