package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutMouseMode(t *testing.T) {
	if graphicsWithoutMouseMode(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutMouseMode(`<domain><devices><graphics type="spice"><clipboard copypaste="maybe"></clipboard></graphics></devices></domain>`) {
		t.Fatal("graphics without a mouse element was marked")
	}
	if graphicsWithoutMouseMode(`<domain><devices><graphics type="spice" compression="auto"></graphics></devices></domain>`) {
		t.Fatal("graphics without a mouse element was marked")
	}
	if !graphicsWithoutMouseMode(`<domain><devices><graphics type="spice"><mouse></mouse></graphics></devices></domain>`) {
		t.Fatal("mouse without mode was not marked")
	}
	if !graphicsWithoutMouseMode(`<domain><devices><graphics type="spice"><mouse mode=""></mouse></graphics></devices></domain>`) {
		t.Fatal("blank mouse mode was not marked")
	}
	if !graphicsWithoutMouseMode(`<domain><devices><graphics type="spice"><mouse mode="  "></mouse></graphics></devices></domain>`) {
		t.Fatal("padded blank mouse mode was not marked")
	}
	for _, value := range []string{"maybe", "on", "off", "yes", "no", "auto"} {
		if !graphicsWithoutMouseMode(`<domain><devices><graphics type="spice"><clipboard copypaste="yes"></clipboard><mouse mode="` + value + `"></mouse></graphics></devices></domain>`) {
			t.Fatalf("mouse mode %q was not marked", value)
		}
	}
	for _, value := range []string{"server", "client", " Server ", "CLIENT"} {
		if graphicsWithoutMouseMode(`<domain><devices><graphics type="spice"><mouse mode="` + value + `"></mouse></graphics></devices></domain>`) {
			t.Fatalf("known mouse mode %q was marked", value)
		}
	}
	if !graphicsWithoutMouseMode(`<domain><devices><graphics type="vnc"><mouse mode="client"></mouse></graphics><graphics type="spice"><mouse mode="maybe"></mouse></graphics></devices></domain>`) {
		t.Fatal("a second console with an invalid mouse mode was not marked")
	}
	if graphicsWithoutMouseMode("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if graphicsWithoutMouseMode("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingGraphicsMouseMode(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsMouseMode": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsmousemode", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台鼠标模式", "mouse", "server", "client", "不改控制台", "data-tip", "没有写明图形控制台剪贴板"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsmousemode", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "鼠标模式已写成 server 或 client") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
