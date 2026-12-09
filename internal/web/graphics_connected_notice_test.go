package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutConnected(t *testing.T) {
	if graphicsWithoutConnected(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutConnected(`<domain><devices><graphics type="vnc" port="5900"></graphics></devices></domain>`) {
		t.Fatal("graphics without connected was marked")
	}
	if !graphicsWithoutConnected(`<domain><devices><graphics type="vnc" connected=""></graphics></devices></domain>`) {
		t.Fatal("empty connected was not marked")
	}
	if !graphicsWithoutConnected(`<domain><devices><graphics type="spice" connected="  "></graphics></devices></domain>`) {
		t.Fatal("blank connected was not marked")
	}
	if !graphicsWithoutConnected(`<domain><devices><graphics type="vnc" connected="other"></graphics></devices></domain>`) {
		t.Fatal("unknown connected was not marked")
	}
	for _, value := range []string{"connect", "disconnect", "keep", " Keep "} {
		if graphicsWithoutConnected(`<domain><devices><graphics type="vnc" connected="` + value + `"></graphics></devices></domain>`) {
			t.Fatalf("%s was marked", value)
		}
	}
	if !graphicsWithoutConnected(`<domain><devices><graphics type="vnc" connected="connect"></graphics><graphics type="spice" connected="maybe"></graphics></devices></domain>`) {
		t.Fatal("one unknown connected value among known values was not marked")
	}
	if graphicsWithoutConnected("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if graphicsWithoutConnected("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingGraphicsConnected(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsConnected": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsconnected", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台连接状态", "connected", "不改控制台", "data-tip", "没有写明图形控制台类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsconnected", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有图形控制台，但 connected") {
		t.Fatal("empty data rendered the missing notice")
	}
}
