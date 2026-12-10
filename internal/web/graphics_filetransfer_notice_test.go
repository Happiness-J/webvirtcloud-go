package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutFileTransfer(t *testing.T) {
	if graphicsWithoutFileTransfer(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutFileTransfer(`<domain><devices><graphics type="spice"><mouse mode="maybe"></mouse></graphics></devices></domain>`) {
		t.Fatal("graphics without a filetransfer element was marked")
	}
	if graphicsWithoutFileTransfer(`<domain><devices><graphics type="spice" compression="auto"></graphics></devices></domain>`) {
		t.Fatal("graphics without a filetransfer element was marked")
	}
	if !graphicsWithoutFileTransfer(`<domain><devices><graphics type="spice"><filetransfer></filetransfer></graphics></devices></domain>`) {
		t.Fatal("filetransfer without enable was not marked")
	}
	if !graphicsWithoutFileTransfer(`<domain><devices><graphics type="spice"><filetransfer enable=""></filetransfer></graphics></devices></domain>`) {
		t.Fatal("blank filetransfer enable was not marked")
	}
	if !graphicsWithoutFileTransfer(`<domain><devices><graphics type="spice"><filetransfer enable="  "></filetransfer></graphics></devices></domain>`) {
		t.Fatal("padded blank filetransfer enable was not marked")
	}
	for _, value := range []string{"maybe", "on", "off", "true", "false", "auto", "server", "client"} {
		if !graphicsWithoutFileTransfer(`<domain><devices><graphics type="spice"><mouse mode="client"></mouse><filetransfer enable="` + value + `"></filetransfer></graphics></devices></domain>`) {
			t.Fatalf("filetransfer enable %q was not marked", value)
		}
	}
	for _, value := range []string{"yes", "no", " Yes ", "NO"} {
		if graphicsWithoutFileTransfer(`<domain><devices><graphics type="spice"><filetransfer enable="` + value + `"></filetransfer></graphics></devices></domain>`) {
			t.Fatalf("known filetransfer enable %q was marked", value)
		}
	}
	if !graphicsWithoutFileTransfer(`<domain><devices><graphics type="vnc"><filetransfer enable="yes"></filetransfer></graphics><graphics type="spice"><filetransfer enable="maybe"></filetransfer></graphics></devices></domain>`) {
		t.Fatal("a second console with an invalid filetransfer enable was not marked")
	}
	if graphicsWithoutFileTransfer("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if graphicsWithoutFileTransfer("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingGraphicsFileTransfer(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsFileTransfer": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsfiletransfer", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台文件传输", "filetransfer", "yes", "no", "不改控制台", "data-tip", "没有写明图形控制台鼠标模式"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsfiletransfer", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "文件传输已写成 yes 或 no") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
