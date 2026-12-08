package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutListenType(t *testing.T) {
	if graphicsWithoutListenType(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if !graphicsWithoutListenType(`<domain><devices><graphics type="vnc" listen="127.0.0.1"></graphics></devices></domain>`) {
		t.Fatal("graphics without a listen element was not marked")
	}
	if !graphicsWithoutListenType(`<domain><devices><graphics type="vnc"><listen address="127.0.0.1"></listen></graphics></devices></domain>`) {
		t.Fatal("listen without a type was not marked")
	}
	if !graphicsWithoutListenType(`<domain><devices><graphics type="vnc"><listen type="  " address="127.0.0.1"></listen></graphics></devices></domain>`) {
		t.Fatal("blank listen type was not marked")
	}
	if !graphicsWithoutListenType(`<domain><devices><graphics type="spice"><listen type="other"></listen></graphics></devices></domain>`) {
		t.Fatal("unknown listen type was not marked")
	}
	for _, kind := range []string{"address", "network", "socket", "none"} {
		if graphicsWithoutListenType(`<domain><devices><graphics type="vnc"><listen type="` + kind + `"></listen></graphics></devices></domain>`) {
			t.Fatalf("%s was marked", kind)
		}
	}
	if !graphicsWithoutListenType(`<domain><devices><graphics type="vnc"><listen type="address"></listen></graphics><graphics type="spice"></graphics></devices></domain>`) {
		t.Fatal("one graphics device without a listen type was not marked")
	}
	if graphicsWithoutListenType(`<domain><devices><graphics><listen type="address"></listen></graphics></devices></domain>`) {
		t.Fatal("known listen type without a graphics protocol was marked")
	}
	if graphicsWithoutListenType("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if graphicsWithoutListenType("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingGraphicsListenType(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsListenType": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicslistentype", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台监听类型", "listen", "address", "socket", "none", "不改控制台", "data-tip", "没有写明图形控制台类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicslistentype", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有图形控制台，但没有把 listen type") {
		t.Fatal("empty data rendered the missing notice")
	}
}
