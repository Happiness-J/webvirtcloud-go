package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutPort(t *testing.T) {
	if graphicsWithoutPort(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutPort(`<domain><devices><graphics type="vnc"></graphics></devices></domain>`) {
		t.Fatal("omitted port was marked")
	}
	if graphicsWithoutPort(`<domain><devices><graphics type="spice" port="5900"></graphics></devices></domain>`) {
		t.Fatal("numeric port was marked")
	}
	if graphicsWithoutPort(`<domain><devices><graphics type="vnc" port="0"></graphics></devices></domain>`) {
		t.Fatal("port zero was marked")
	}
	if !graphicsWithoutPort(`<domain><devices><graphics type="vnc" port="  "></graphics></devices></domain>`) {
		t.Fatal("blank port was not marked")
	}
	if !graphicsWithoutPort(`<domain><devices><graphics type="spice" port=""></graphics></devices></domain>`) {
		t.Fatal("empty port was not marked")
	}
	if !graphicsWithoutPort(`<domain><devices><graphics type="rdp" port="other"></graphics></devices></domain>`) {
		t.Fatal("non-numeric port was not marked")
	}
	if !graphicsWithoutPort(`<domain><devices><graphics type="vnc" port="-1"></graphics></devices></domain>`) {
		t.Fatal("negative port was not marked")
	}
	if graphicsWithoutPort(`<domain><devices><graphics type="vnc" port="5900"></graphics><graphics type="spice" port="5901"></graphics></devices></domain>`) {
		t.Fatal("known ports were marked")
	}
	if !graphicsWithoutPort(`<domain><devices><graphics type="vnc" port="5900"></graphics><graphics type="spice" port=" "></graphics></devices></domain>`) {
		t.Fatal("one blank port among known ports was not marked")
	}
	if graphicsWithoutPort(`<domain><devices><graphics port="5900"></graphics></devices></domain>`) {
		t.Fatal("known port without a type was marked")
	}
	if graphicsWithoutPort("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if graphicsWithoutPort("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingGraphicsPort(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsPort": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsport", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台端口", "port", "不改控制台", "data-tip", "没有写明图形控制台类型", "省略"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsport", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有图形控制台，但 port") {
		t.Fatal("empty data rendered the missing notice")
	}
}
