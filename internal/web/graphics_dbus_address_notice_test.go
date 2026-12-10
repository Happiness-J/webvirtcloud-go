package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutDBusAddress(t *testing.T) {
	if graphicsWithoutDBusAddress(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutDBusAddress(`<domain><devices><graphics type="dbus"></graphics></devices></domain>`) {
		t.Fatal("graphics without an address attribute was marked")
	}
	if graphicsWithoutDBusAddress(`<domain><devices><graphics type="spice"><address type="pci"></address></graphics></devices></domain>`) {
		t.Fatal("an address element without the address attribute was marked")
	}
	if graphicsWithoutDBusAddress(`<domain><devices><graphics type="spice"><address type=""></address></graphics></devices></domain>`) {
		t.Fatal("a blank address type was treated as a blank bus address")
	}
	if !graphicsWithoutDBusAddress(`<domain><devices><graphics type="dbus" address=""></graphics></devices></domain>`) {
		t.Fatal("blank address was not marked")
	}
	if !graphicsWithoutDBusAddress(`<domain><devices><graphics type="dbus" address="  "></graphics></devices></domain>`) {
		t.Fatal("padded blank address was not marked")
	}
	if graphicsWithoutDBusAddress(`<domain><devices><graphics type="dbus" address="org.example.Display"></graphics></devices></domain>`) {
		t.Fatal("a filled address was marked")
	}
	if !graphicsWithoutDBusAddress(`<domain><devices><graphics type="vnc" address="org.example.Display"></graphics><graphics type="dbus" address=""></graphics></devices></domain>`) {
		t.Fatal("a second console with a blank address was not marked")
	}
	if graphicsWithoutDBusAddress("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if graphicsWithoutDBusAddress("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingGraphicsDBusAddress(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsDBusAddress": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsdbusaddress", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台总线地址", "address", "不改控制台", "data-tip", "没有写明图形控制台地址"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsdbusaddress", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "总线地址已填写") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
