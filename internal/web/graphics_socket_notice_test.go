package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutSocket(t *testing.T) {
	if graphicsWithoutSocket(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutSocket(`<domain><devices><graphics type="spice"></graphics></devices></domain>`) {
		t.Fatal("graphics without a socket attribute was marked")
	}
	if graphicsWithoutSocket(`<domain><devices><graphics type="spice" websocket=""></graphics></devices></domain>`) {
		t.Fatal("a blank websocket was treated as a blank socket path")
	}
	if !graphicsWithoutSocket(`<domain><devices><graphics type="spice" socket=""></graphics></devices></domain>`) {
		t.Fatal("blank socket was not marked")
	}
	if !graphicsWithoutSocket(`<domain><devices><graphics type="spice" socket="  "></graphics></devices></domain>`) {
		t.Fatal("padded blank socket was not marked")
	}
	for _, value := range []string{"console.sock", "run/spice.sock", "relative/console.sock", `C:\spice.sock`, "yes", "no", "-1"} {
		if !graphicsWithoutSocket(`<domain><devices><graphics type="spice" websocket="5900" socket="` + value + `"></graphics></devices></domain>`) {
			t.Fatalf("socket %q was not marked", value)
		}
	}
	for _, value := range []string{"/run/spice.sock", " /var/run/console.sock ", "/tmp/graphics.sock"} {
		if graphicsWithoutSocket(`<domain><devices><graphics type="spice" websocket="" socket="` + value + `"></graphics></devices></domain>`) {
			t.Fatalf("absolute socket %q was marked", value)
		}
	}
	if !graphicsWithoutSocket(`<domain><devices><graphics type="vnc" socket="/run/vnc.sock"></graphics><graphics type="spice" socket="console.sock"></graphics></devices></domain>`) {
		t.Fatal("a second console with a relative socket was not marked")
	}
	if graphicsWithoutSocket("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if graphicsWithoutSocket("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingGraphicsSocket(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsSocket": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicssocket", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台套接字", "socket", "绝对路径", "不改控制台", "data-tip", "没有写明图形控制台网页套接字"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicssocket", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "套接字已写成绝对路径") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
