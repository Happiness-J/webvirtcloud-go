package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutWebsocket(t *testing.T) {
	if graphicsWithoutWebsocket(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutWebsocket(`<domain><devices><graphics type="vnc" port="5900"></graphics></devices></domain>`) {
		t.Fatal("graphics without websocket was marked")
	}
	if !graphicsWithoutWebsocket(`<domain><devices><graphics type="vnc" websocket=""></graphics></devices></domain>`) {
		t.Fatal("empty websocket was not marked")
	}
	if !graphicsWithoutWebsocket(`<domain><devices><graphics type="spice" websocket="  "></graphics></devices></domain>`) {
		t.Fatal("blank websocket was not marked")
	}
	if !graphicsWithoutWebsocket(`<domain><devices><graphics type="vnc" websocket="other"></graphics></devices></domain>`) {
		t.Fatal("nonnumeric websocket was not marked")
	}
	if !graphicsWithoutWebsocket(`<domain><devices><graphics type="vnc" websocket="-2"></graphics></devices></domain>`) {
		t.Fatal("negative websocket other than -1 was not marked")
	}
	for _, value := range []string{"-1", "0", "5700"} {
		if graphicsWithoutWebsocket(`<domain><devices><graphics type="vnc" websocket="` + value + `"></graphics></devices></domain>`) {
			t.Fatalf("%s was marked", value)
		}
	}
	if !graphicsWithoutWebsocket(`<domain><devices><graphics type="vnc" websocket="-1"></graphics><graphics type="spice" websocket="no"></graphics></devices></domain>`) {
		t.Fatal("one invalid websocket among valid values was not marked")
	}
	if graphicsWithoutWebsocket("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if graphicsWithoutWebsocket("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingGraphicsWebsocket(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsWebsocket": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicswebsocket", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台网页套接字", "websocket", "不改控制台", "data-tip", "没有写明图形控制台端口"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicswebsocket", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有图形控制台，但 websocket") {
		t.Fatal("empty data rendered the missing notice")
	}
}
