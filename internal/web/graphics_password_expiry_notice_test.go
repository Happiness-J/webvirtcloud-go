package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutPasswordExpiry(t *testing.T) {
	if graphicsWithoutPasswordExpiry(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutPasswordExpiry(`<domain><devices><graphics type="vnc"></graphics></devices></domain>`) {
		t.Fatal("graphics without a password was marked")
	}
	if !graphicsWithoutPasswordExpiry(`<domain><devices><graphics type="vnc" passwd="set"></graphics></devices></domain>`) {
		t.Fatal("password without expiry was not marked")
	}
	if !graphicsWithoutPasswordExpiry(`<domain><devices><graphics type="spice" passwd="set" passwdValidTo=""></graphics></devices></domain>`) {
		t.Fatal("empty expiry was not marked")
	}
	if !graphicsWithoutPasswordExpiry(`<domain><devices><graphics type="vnc" passwd="set" passwdValidTo="  "></graphics></devices></domain>`) {
		t.Fatal("blank expiry was not marked")
	}
	if graphicsWithoutPasswordExpiry(`<domain><devices><graphics type="vnc" passwd="set" passwdValidTo="2026-12-31T00:00:00"></graphics></devices></domain>`) {
		t.Fatal("filled expiry was marked")
	}
	if !graphicsWithoutPasswordExpiry(`<domain><devices><graphics type="vnc" passwd="set" passwdValidTo="2026-12-31T00:00:00"></graphics><graphics type="spice" passwd="set"></graphics></devices></domain>`) {
		t.Fatal("one missing expiry among filled expiries was not marked")
	}
	if graphicsWithoutPasswordExpiry("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if graphicsWithoutPasswordExpiry("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingGraphicsPasswordExpiry(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsPasswordExpiry": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicspasswordexpiry", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台口令有效期", "passwdValidTo", "不显示口令", "不改控制台", "data-tip", "没有写明图形控制台密码"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"secret", "set", "2026-12-31"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered notice exposed %s", secret)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicspasswordexpiry", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有图形控制台，且填写了 passwd") {
		t.Fatal("empty data rendered the missing notice")
	}
}
