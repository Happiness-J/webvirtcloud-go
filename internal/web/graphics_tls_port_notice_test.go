package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutTLSPort(t *testing.T) {
	if graphicsWithoutTLSPort(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutTLSPort(`<domain><devices><graphics type="spice" port="5900"></graphics></devices></domain>`) {
		t.Fatal("graphics without tlsPort was marked")
	}
	if !graphicsWithoutTLSPort(`<domain><devices><graphics type="spice" tlsPort=""></graphics></devices></domain>`) {
		t.Fatal("empty tlsPort was not marked")
	}
	if !graphicsWithoutTLSPort(`<domain><devices><graphics type="vnc" tlsPort="  "></graphics></devices></domain>`) {
		t.Fatal("blank tlsPort was not marked")
	}
	if !graphicsWithoutTLSPort(`<domain><devices><graphics type="spice" tlsPort="other"></graphics></devices></domain>`) {
		t.Fatal("nonnumeric tlsPort was not marked")
	}
	if !graphicsWithoutTLSPort(`<domain><devices><graphics type="spice" tlsPort="-1"></graphics></devices></domain>`) {
		t.Fatal("negative tlsPort was not marked")
	}
	for _, value := range []string{"0", "5901"} {
		if graphicsWithoutTLSPort(`<domain><devices><graphics type="spice" tlsPort="` + value + `"></graphics></devices></domain>`) {
			t.Fatalf("%s was marked", value)
		}
	}
	if !graphicsWithoutTLSPort(`<domain><devices><graphics type="spice" tlsPort="5901"></graphics><graphics type="vnc" tlsPort="no"></graphics></devices></domain>`) {
		t.Fatal("one invalid tlsPort among valid values was not marked")
	}
	if graphicsWithoutTLSPort("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if graphicsWithoutTLSPort("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingGraphicsTLSPort(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsTLSPort": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicstlsport", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台安全通道", "tlsPort", "不改控制台", "data-tip", "没有写明图形控制台监听类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicstlsport", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有图形控制台，但 tlsPort") {
		t.Fatal("empty data rendered the missing notice")
	}
}
