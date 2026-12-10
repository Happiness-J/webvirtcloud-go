package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutUsername(t *testing.T) {
	if graphicsWithoutUsername(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutUsername(`<domain><devices><graphics type="vnc"></graphics></devices></domain>`) {
		t.Fatal("graphics without a username attribute was marked")
	}
	if graphicsWithoutUsername(`<domain><devices><graphics type="vnc" passwd=""></graphics></devices></domain>`) {
		t.Fatal("a blank password was treated as a blank username")
	}
	if !graphicsWithoutUsername(`<domain><devices><graphics type="vnc" username=""></graphics></devices></domain>`) {
		t.Fatal("blank username was not marked")
	}
	if !graphicsWithoutUsername(`<domain><devices><graphics type="vnc" username="  "></graphics></devices></domain>`) {
		t.Fatal("padded blank username was not marked")
	}
	if graphicsWithoutUsername(`<domain><devices><graphics type="vnc" username="console"></graphics></devices></domain>`) {
		t.Fatal("filled username was marked")
	}
	if !graphicsWithoutUsername(`<domain><devices><graphics type="spice" username="console"></graphics><graphics type="vnc" username=""></graphics></devices></domain>`) {
		t.Fatal("a second console with a blank username was not marked")
	}
	if graphicsWithoutUsername("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if graphicsWithoutUsername("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingGraphicsUsername(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsUsername": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsusername", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台用户名", "username", "不显示用户名内容", "不改控制台", "data-tip", "没有写明图形控制台密码"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "console") {
		t.Fatal("rendered notice exposed a username value")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsusername", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "用户名已填写") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有图形控制台并填写了 username，但值为空") {
		t.Fatal("empty data rendered the missing notice")
	}
}
