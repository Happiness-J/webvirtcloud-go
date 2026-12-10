package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutXAuth(t *testing.T) {
	if graphicsWithoutXAuth(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutXAuth(`<domain><devices><graphics type="sdl"></graphics></devices></domain>`) {
		t.Fatal("graphics without an xauth attribute was marked")
	}
	if graphicsWithoutXAuth(`<domain><devices><graphics type="sdl" display=""></graphics></devices></domain>`) {
		t.Fatal("a blank display was treated as a blank authentication file")
	}
	if !graphicsWithoutXAuth(`<domain><devices><graphics type="sdl" xauth=""></graphics></devices></domain>`) {
		t.Fatal("blank xauth was not marked")
	}
	if !graphicsWithoutXAuth(`<domain><devices><graphics type="sdl" xauth="  "></graphics></devices></domain>`) {
		t.Fatal("padded blank xauth was not marked")
	}
	for _, value := range []string{"Xauthority", ".Xauthority", "home/user/.Xauthority", "relative/auth", `C:\auth`, "yes", "no"} {
		if !graphicsWithoutXAuth(`<domain><devices><graphics type="sdl" display=":0.0" xauth="` + value + `"></graphics></devices></domain>`) {
			t.Fatalf("xauth %q was not marked", value)
		}
	}
	for _, value := range []string{"/root/.Xauthority", " /run/user/auth ", "/home/guest/.Xauthority"} {
		if graphicsWithoutXAuth(`<domain><devices><graphics type="sdl" display="" xauth="` + value + `"></graphics></devices></domain>`) {
			t.Fatalf("absolute xauth %q was marked", value)
		}
	}
	if !graphicsWithoutXAuth(`<domain><devices><graphics type="vnc" xauth="/root/.Xauthority"></graphics><graphics type="desktop" xauth=".Xauthority"></graphics></devices></domain>`) {
		t.Fatal("a second console with a relative xauth was not marked")
	}
	if graphicsWithoutXAuth("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if graphicsWithoutXAuth("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingGraphicsXAuth(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsXAuth": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsxauth", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台认证", "xauth", "绝对路径", "不改控制台", "data-tip", "没有写明图形控制台显示"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsxauth", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "认证文件已写成绝对路径") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
