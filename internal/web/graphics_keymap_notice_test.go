package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutKeymap(t *testing.T) {
	if graphicsWithoutKeymap(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if !graphicsWithoutKeymap(`<domain><devices><graphics type="vnc" port="5900"></graphics></devices></domain>`) {
		t.Fatal("graphics without a keymap was not marked")
	}
	if !graphicsWithoutKeymap(`<domain><devices><graphics type="spice" keymap=""></graphics></devices></domain>`) {
		t.Fatal("empty keymap was not marked")
	}
	if !graphicsWithoutKeymap(`<domain><devices><graphics type="vnc" keymap="  "></graphics></devices></domain>`) {
		t.Fatal("blank keymap was not marked")
	}
	if graphicsWithoutKeymap(`<domain><devices><graphics type="vnc" keymap="en-us"></graphics></devices></domain>`) {
		t.Fatal("filled keymap was marked")
	}
	if !graphicsWithoutKeymap(`<domain><devices><graphics type="vnc" keymap="en-us"></graphics><graphics type="spice"></graphics></devices></domain>`) {
		t.Fatal("one missing keymap among filled keymaps was not marked")
	}
	if graphicsWithoutKeymap("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if graphicsWithoutKeymap("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingGraphicsKeymap(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsKeymap": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicskeymap", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台键位", "keymap", "不改控制台", "data-tip", "没有写明图形控制台类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicskeymap", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有图形控制台，但没有填写 keymap") {
		t.Fatal("empty data rendered the missing notice")
	}
}
