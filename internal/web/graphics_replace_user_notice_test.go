package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutReplaceUser(t *testing.T) {
	if graphicsWithoutReplaceUser(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutReplaceUser(`<domain><devices><graphics type="vnc"></graphics></devices></domain>`) {
		t.Fatal("graphics without a replaceUser attribute was marked")
	}
	if graphicsWithoutReplaceUser(`<domain><devices><graphics type="vnc" multiUser=""></graphics></devices></domain>`) {
		t.Fatal("multiUser was treated as a missing replace-user switch")
	}
	if !graphicsWithoutReplaceUser(`<domain><devices><graphics type="vnc" replaceUser=""></graphics></devices></domain>`) {
		t.Fatal("blank replaceUser was not marked")
	}
	if !graphicsWithoutReplaceUser(`<domain><devices><graphics type="vnc" replaceUser="  "></graphics></devices></domain>`) {
		t.Fatal("padded blank replaceUser was not marked")
	}
	if !graphicsWithoutReplaceUser(`<domain><devices><graphics type="vnc" replaceUser="maybe"></graphics></devices></domain>`) {
		t.Fatal("replaceUser other than yes or no was not marked")
	}
	if graphicsWithoutReplaceUser(`<domain><devices><graphics type="vnc" replaceUser="yes"></graphics></devices></domain>`) {
		t.Fatal("replaceUser yes was marked")
	}
	if graphicsWithoutReplaceUser(`<domain><devices><graphics type="vnc" replaceUser="NO"></graphics></devices></domain>`) {
		t.Fatal("replaceUser no was marked")
	}
	if !graphicsWithoutReplaceUser(`<domain><devices><graphics type="spice" replaceUser="yes"></graphics><graphics type="vnc" replaceUser="on"></graphics></devices></domain>`) {
		t.Fatal("a second console with an invalid replaceUser was not marked")
	}
	if graphicsWithoutReplaceUser("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if graphicsWithoutReplaceUser("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingGraphicsReplaceUser(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsReplaceUser": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsreplaceuser", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台替换用户", "replaceUser", "不改控制台", "data-tip", "没有写明图形控制台多用户"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsreplaceuser", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "替换用户已写成 yes 或 no") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
