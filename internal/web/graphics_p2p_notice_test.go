package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutP2P(t *testing.T) {
	if graphicsWithoutP2P(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutP2P(`<domain><devices><graphics type="dbus"></graphics></devices></domain>`) {
		t.Fatal("graphics without a p2p attribute was marked")
	}
	if graphicsWithoutP2P(`<domain><devices><graphics type="dbus" address=""></graphics></devices></domain>`) {
		t.Fatal("a blank bus address was treated as a blank peer-to-peer switch")
	}
	if !graphicsWithoutP2P(`<domain><devices><graphics type="dbus" p2p=""></graphics></devices></domain>`) {
		t.Fatal("blank p2p was not marked")
	}
	if !graphicsWithoutP2P(`<domain><devices><graphics type="dbus" p2p="  "></graphics></devices></domain>`) {
		t.Fatal("padded blank p2p was not marked")
	}
	if !graphicsWithoutP2P(`<domain><devices><graphics type="dbus" p2p="maybe"></graphics></devices></domain>`) {
		t.Fatal("p2p other than yes or no was not marked")
	}
	if graphicsWithoutP2P(`<domain><devices><graphics type="dbus" p2p="yes"></graphics></devices></domain>`) {
		t.Fatal("p2p yes was marked")
	}
	if graphicsWithoutP2P(`<domain><devices><graphics type="dbus" p2p="NO"></graphics></devices></domain>`) {
		t.Fatal("p2p no was marked")
	}
	if !graphicsWithoutP2P(`<domain><devices><graphics type="vnc" p2p="yes"></graphics><graphics type="dbus" p2p="on"></graphics></devices></domain>`) {
		t.Fatal("a second console with an invalid p2p was not marked")
	}
	if graphicsWithoutP2P("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if graphicsWithoutP2P("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingGraphicsP2P(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsP2P": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsp2p", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台点对点", "p2p", "不改控制台", "data-tip", "没有写明图形控制台总线地址"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsp2p", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "点对点已写成 yes 或 no") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
