package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutAutoport(t *testing.T) {
	if graphicsWithoutAutoport(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutAutoport(`<domain><devices><graphics type="vnc" port="5900"></graphics></devices></domain>`) {
		t.Fatal("graphics without autoport was marked")
	}
	if !graphicsWithoutAutoport(`<domain><devices><graphics type="vnc" autoport=""></graphics></devices></domain>`) {
		t.Fatal("empty autoport was not marked")
	}
	if !graphicsWithoutAutoport(`<domain><devices><graphics type="spice" autoport="  "></graphics></devices></domain>`) {
		t.Fatal("blank autoport was not marked")
	}
	if !graphicsWithoutAutoport(`<domain><devices><graphics type="vnc" autoport="other"></graphics></devices></domain>`) {
		t.Fatal("unknown autoport was not marked")
	}
	for _, value := range []string{"yes", "no", " YES ", "No"} {
		if graphicsWithoutAutoport(`<domain><devices><graphics type="vnc" autoport="` + value + `"></graphics></devices></domain>`) {
			t.Fatalf("%s was marked", value)
		}
	}
	if !graphicsWithoutAutoport(`<domain><devices><graphics type="vnc" autoport="yes"></graphics><graphics type="spice" autoport="maybe"></graphics></devices></domain>`) {
		t.Fatal("one unknown autoport among known values was not marked")
	}
	if graphicsWithoutAutoport("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if graphicsWithoutAutoport("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingGraphicsAutoport(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsAutoport": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsautoport", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台自动端口", "autoport", "不改控制台", "data-tip", "没有写明图形控制台端口"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsautoport", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有图形控制台，但 autoport") {
		t.Fatal("empty data rendered the missing notice")
	}
}
