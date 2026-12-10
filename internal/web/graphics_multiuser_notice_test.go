package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutMultiUser(t *testing.T) {
	if graphicsWithoutMultiUser(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutMultiUser(`<domain><devices><graphics type="vnc"></graphics></devices></domain>`) {
		t.Fatal("graphics without a multiUser attribute was marked")
	}
	if graphicsWithoutMultiUser(`<domain><devices><graphics type="vnc" p2p=""></graphics></devices></domain>`) {
		t.Fatal("a blank peer-to-peer switch was treated as a blank multi-user switch")
	}
	if !graphicsWithoutMultiUser(`<domain><devices><graphics type="vnc" multiUser=""></graphics></devices></domain>`) {
		t.Fatal("blank multiUser was not marked")
	}
	if !graphicsWithoutMultiUser(`<domain><devices><graphics type="vnc" multiUser="  "></graphics></devices></domain>`) {
		t.Fatal("padded blank multiUser was not marked")
	}
	if !graphicsWithoutMultiUser(`<domain><devices><graphics type="vnc" multiUser="maybe"></graphics></devices></domain>`) {
		t.Fatal("multiUser other than yes or no was not marked")
	}
	if graphicsWithoutMultiUser(`<domain><devices><graphics type="vnc" multiUser="yes"></graphics></devices></domain>`) {
		t.Fatal("multiUser yes was marked")
	}
	if graphicsWithoutMultiUser(`<domain><devices><graphics type="vnc" multiUser="NO"></graphics></devices></domain>`) {
		t.Fatal("multiUser no was marked")
	}
	if !graphicsWithoutMultiUser(`<domain><devices><graphics type="spice" multiUser="yes"></graphics><graphics type="vnc" multiUser="on"></graphics></devices></domain>`) {
		t.Fatal("a second console with an invalid multiUser was not marked")
	}
	if graphicsWithoutMultiUser("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if graphicsWithoutMultiUser("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingGraphicsMultiUser(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsMultiUser": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsmultiuser", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台多用户", "multiUser", "不改控制台", "data-tip", "没有写明图形控制台点对点"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsmultiuser", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "多用户已写成 yes 或 no") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
