package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutSharePolicy(t *testing.T) {
	if graphicsWithoutSharePolicy(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutSharePolicy(`<domain><devices><graphics type="spice"></graphics></devices></domain>`) {
		t.Fatal("graphics without sharePolicy was marked")
	}
	if !graphicsWithoutSharePolicy(`<domain><devices><graphics type="spice" sharePolicy=""></graphics></devices></domain>`) {
		t.Fatal("empty sharePolicy was not marked")
	}
	if !graphicsWithoutSharePolicy(`<domain><devices><graphics type="vnc" sharePolicy="  "></graphics></devices></domain>`) {
		t.Fatal("blank sharePolicy was not marked")
	}
	if !graphicsWithoutSharePolicy(`<domain><devices><graphics type="spice" sharePolicy="other"></graphics></devices></domain>`) {
		t.Fatal("unknown sharePolicy was not marked")
	}
	for _, value := range []string{"allow-exclusive", "force-shared", "ignore", " Ignore "} {
		if graphicsWithoutSharePolicy(`<domain><devices><graphics type="spice" sharePolicy="` + value + `"></graphics></devices></domain>`) {
			t.Fatalf("%s was marked", value)
		}
	}
	if !graphicsWithoutSharePolicy(`<domain><devices><graphics type="spice" sharePolicy="ignore"></graphics><graphics type="vnc" sharePolicy="maybe"></graphics></devices></domain>`) {
		t.Fatal("one unknown share policy among known policies was not marked")
	}
	if graphicsWithoutSharePolicy("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if graphicsWithoutSharePolicy("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingGraphicsSharePolicy(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsSharePolicy": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicssharepolicy", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台共享策略", "sharePolicy", "不改控制台", "data-tip", "没有写明图形控制台监听类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicssharepolicy", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有图形控制台，但 sharePolicy") {
		t.Fatal("empty data rendered the missing notice")
	}
}
