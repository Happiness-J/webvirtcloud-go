package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutPassword(t *testing.T) {
	if graphicsWithoutPassword(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if !graphicsWithoutPassword(`<domain><devices><graphics type="vnc" port="5900"></graphics></devices></domain>`) {
		t.Fatal("graphics without a password was not marked")
	}
	if !graphicsWithoutPassword(`<domain><devices><graphics type="spice" passwd=""></graphics></devices></domain>`) {
		t.Fatal("empty password was not marked")
	}
	if !graphicsWithoutPassword(`<domain><devices><graphics type="vnc" passwd="  "></graphics></devices></domain>`) {
		t.Fatal("blank password was not marked")
	}
	if graphicsWithoutPassword(`<domain><devices><graphics type="vnc" passwd="set"></graphics></devices></domain>`) {
		t.Fatal("filled password was marked")
	}
	redacted := `<domain><devices><graphics type="vnc" passwd="do-not-copy"></graphics></devices></domain>`
	if graphicsWithoutPassword(redacted) {
		t.Fatal("redacted but present password was marked missing")
	}
	if !graphicsWithoutPassword(`<domain><devices><graphics type="vnc" passwd="set"></graphics><graphics type="spice"></graphics></devices></domain>`) {
		t.Fatal("one missing password among filled passwords was not marked")
	}
	if graphicsWithoutPassword("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if graphicsWithoutPassword("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingGraphicsPassword(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsPassword": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicspassword", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台密码", "passwd", "不显示口令", "不改控制台", "data-tip", "没有写明图形控制台类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "secret") || strings.Contains(body, "set") {
		t.Fatal("rendered notice exposed a password value")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicspassword", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有图形控制台，但没有填写 passwd") {
		t.Fatal("empty data rendered the missing notice")
	}
}
