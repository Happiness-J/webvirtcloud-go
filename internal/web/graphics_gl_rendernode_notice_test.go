package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutGLRenderNode(t *testing.T) {
	if graphicsWithoutGLRenderNode(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutGLRenderNode(`<domain><devices><graphics type="spice"><gl enable="yes"></gl></graphics></devices></domain>`) {
		t.Fatal("gl without a rendernode attribute was marked")
	}
	if graphicsWithoutGLRenderNode(`<domain><devices><graphics type="spice"><playback compression="on"></playback></graphics></devices></domain>`) {
		t.Fatal("graphics without a gl element was marked")
	}
	if !graphicsWithoutGLRenderNode(`<domain><devices><graphics type="spice"><gl rendernode=""></gl></graphics></devices></domain>`) {
		t.Fatal("blank rendernode was not marked")
	}
	if !graphicsWithoutGLRenderNode(`<domain><devices><graphics type="spice"><gl rendernode="  "></gl></graphics></devices></domain>`) {
		t.Fatal("padded blank rendernode was not marked")
	}
	for _, value := range []string{"renderD128", "dev/dri/renderD128", "relative/node", "C:\\render", "yes", "no"} {
		if !graphicsWithoutGLRenderNode(`<domain><devices><graphics type="spice"><gl enable="yes" rendernode="` + value + `"></gl></graphics></devices></domain>`) {
			t.Fatalf("rendernode %q was not marked", value)
		}
	}
	for _, value := range []string{"/dev/dri/renderD128", " /dev/dri/renderD129 ", "/run/user/render"} {
		if graphicsWithoutGLRenderNode(`<domain><devices><graphics type="spice"><gl enable="maybe" rendernode="` + value + `"></gl></graphics></devices></domain>`) {
			t.Fatalf("absolute rendernode %q was marked", value)
		}
	}
	if !graphicsWithoutGLRenderNode(`<domain><devices><graphics type="vnc"><gl rendernode="/dev/dri/renderD128"></gl></graphics><graphics type="spice"><gl rendernode="renderD129"></gl></graphics></devices></domain>`) {
		t.Fatal("a second console with a relative rendernode was not marked")
	}
	if graphicsWithoutGLRenderNode("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if graphicsWithoutGLRenderNode("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingGraphicsGLRenderNode(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsGLRenderNode": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsglrendernode", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台渲染节点", "rendernode", "绝对路径", "不改控制台", "data-tip", "没有写明图形控制台三维加速"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsglrendernode", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "渲染节点已写成绝对路径") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
