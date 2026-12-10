package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutWait(t *testing.T) {
	if graphicsWithoutWait(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutWait(`<domain><devices><graphics type="vnc"></graphics></devices></domain>`) {
		t.Fatal("graphics without a wait attribute was marked")
	}
	if graphicsWithoutWait(`<domain><devices><graphics type="vnc" multiUser=""></graphics></devices></domain>`) {
		t.Fatal("multiUser was treated as a missing connection-wait switch")
	}
	if !graphicsWithoutWait(`<domain><devices><graphics type="vnc" wait=""></graphics></devices></domain>`) {
		t.Fatal("blank wait was not marked")
	}
	if !graphicsWithoutWait(`<domain><devices><graphics type="vnc" wait="  "></graphics></devices></domain>`) {
		t.Fatal("padded blank wait was not marked")
	}
	if !graphicsWithoutWait(`<domain><devices><graphics type="vnc" wait="maybe"></graphics></devices></domain>`) {
		t.Fatal("wait other than yes or no was not marked")
	}
	if graphicsWithoutWait(`<domain><devices><graphics type="vnc" wait="yes"></graphics></devices></domain>`) {
		t.Fatal("wait yes was marked")
	}
	if graphicsWithoutWait(`<domain><devices><graphics type="vnc" wait="NO"></graphics></devices></domain>`) {
		t.Fatal("wait no was marked")
	}
	if !graphicsWithoutWait(`<domain><devices><graphics type="spice" wait="yes"></graphics><graphics type="vnc" wait="on"></graphics></devices></domain>`) {
		t.Fatal("a second console with an invalid wait was not marked")
	}
	if graphicsWithoutWait("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if graphicsWithoutWait("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingGraphicsWait(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsWait": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicswait", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台连接等待", "wait", "不改控制台", "data-tip", "没有写明图形控制台多用户"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicswait", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "连接等待已写成 yes 或 no") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
