package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutGLEnable(t *testing.T) {
	if graphicsWithoutGLEnable(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutGLEnable(`<domain><devices><graphics type="spice"><playback compression="on"></playback></graphics></devices></domain>`) {
		t.Fatal("graphics without a gl element was marked")
	}
	if graphicsWithoutGLEnable(`<domain><devices><graphics type="spice" compression="on"></graphics></devices></domain>`) {
		t.Fatal("graphics without a gl element was marked")
	}
	if !graphicsWithoutGLEnable(`<domain><devices><graphics type="spice"><gl></gl></graphics></devices></domain>`) {
		t.Fatal("gl without enable was not marked")
	}
	if !graphicsWithoutGLEnable(`<domain><devices><graphics type="spice"><gl enable=""></gl></graphics></devices></domain>`) {
		t.Fatal("blank gl enable was not marked")
	}
	if !graphicsWithoutGLEnable(`<domain><devices><graphics type="spice"><gl enable="  "></gl></graphics></devices></domain>`) {
		t.Fatal("padded blank gl enable was not marked")
	}
	for _, value := range []string{"maybe", "on", "off", "true", "false", "1"} {
		if !graphicsWithoutGLEnable(`<domain><devices><graphics type="spice"><playback compression="on"></playback><gl enable="` + value + `"></gl></graphics></devices></domain>`) {
			t.Fatalf("gl enable %q was not marked", value)
		}
	}
	for _, value := range []string{"yes", "no", " Yes ", "NO"} {
		if graphicsWithoutGLEnable(`<domain><devices><graphics type="spice"><gl enable="` + value + `"></gl></graphics></devices></domain>`) {
			t.Fatalf("known gl enable %q was marked", value)
		}
	}
	if !graphicsWithoutGLEnable(`<domain><devices><graphics type="vnc"><gl enable="yes"></gl></graphics><graphics type="spice"><gl enable="maybe"></gl></graphics></devices></domain>`) {
		t.Fatal("a second console with an invalid gl enable was not marked")
	}
	if graphicsWithoutGLEnable("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if graphicsWithoutGLEnable("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingGraphicsGLEnable(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsGLEnable": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsglenable", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台三维加速", "gl", "yes", "no", "不改控制台", "data-tip", "没有写明图形控制台音频压缩"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsglenable", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "三维加速已写成 yes 或 no") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
