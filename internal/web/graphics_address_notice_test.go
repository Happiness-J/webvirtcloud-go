package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutAddress(t *testing.T) {
	if graphicsWithoutAddress(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a graphics console was marked")
	}
	missing := graphicsWithoutAddress(`<domain><devices><graphics type="vnc" port="5900"><listen type="address"></listen></graphics></devices></domain>`)
	if len(missing) != 1 || missing[0].Type != "vnc" {
		t.Fatal("graphics console without an address type was not marked")
	}
	blank := graphicsWithoutAddress(`<domain><devices><graphics type="spice"><address type="  "></address></graphics></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "spice" {
		t.Fatal("blank address type was not marked")
	}
	unnamed := graphicsWithoutAddress(`<domain><devices><graphics></graphics></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Type != "" {
		t.Fatal("graphics console without a type or address was not marked")
	}
	if graphicsWithoutAddress(`<domain><devices><graphics type="vnc" port="5900"><address type="pci"></address></graphics></devices></domain>`) != nil {
		t.Fatal("graphics console with an address type was marked")
	}
	mixed := graphicsWithoutAddress(`<domain><devices><graphics type="vnc"><address type="pci"></address></graphics><graphics type="spice"></graphics></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "spice" {
		t.Fatal("one unset address among addressed consoles was not marked")
	}
	if graphicsWithoutAddress("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if graphicsWithoutAddress("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingGraphicsAddress(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsAddresses": []missingGraphicsAddress{{Type: "vnc"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsaddress", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台地址", "address type", "不改控制台", "data-tip", "没有写明图形控制台端口", "vnc", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsaddress", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些图形控制台没有填写 address type") {
		t.Fatal("empty data rendered the missing notice")
	}
}
