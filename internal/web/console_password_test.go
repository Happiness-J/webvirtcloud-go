package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

func TestConsolesWithoutPasswordSkipsProtectedDisplays(t *testing.T) {
	got := consolesWithoutPassword([]libvirt.GraphicsDisplay{
		{Type: "vnc", Address: "127.0.0.1"},
		{Type: "spice", Address: "127.0.0.1", Password: true},
		{Type: ""},
	})
	if len(got) != 1 || got[0].Protocol != "vnc" || got[0].Address != "127.0.0.1" {
		t.Fatalf("consoles = %#v", got)
	}
}

func TestVMDetailRendersConsoleWithoutPassword(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"OpenConsoles": []consoleWithoutPassword{{Protocol: "vnc", Address: "127.0.0.1"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "consolepassword", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"控制台没有密码", "vnc", "127.0.0.1", "不改密码"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s", want)
		}
	}
}

func TestVMDetailOffersSPICEDownloadWithoutVNC(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "desk", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Host":           store.Host{ID: "host_1"},
		"VM":             "spice-desk",
		"SPICEOnly":      true,
		"Detail":         libvirt.DomainDetail{Domain: libvirt.Domain{State: "running"}},
		"Video":          videoDevice{Model: "qxl", VRAM: 16},
		"MaxMemoryBytes": uint64(1024),
		"Balloon":        balloonView{},
		"Boot":           bootInventory{},
		"Graphics":       []libvirt.GraphicsDisplay{{Type: "spice", Address: "127.0.0.1", Port: 5901, Password: true}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	if !strings.Contains(body, "/console/host_1/spice-desk/spice.vv") || strings.Contains(body, ">VNC 控制台<") {
		t.Fatalf("spice download link missing or VNC still offered:\n%s", body)
	}
}

func TestSpiceOnly(t *testing.T) {
	if !spiceOnly(`<domain><devices><graphics type="spice" port="5901"></graphics></devices></domain>`) {
		t.Fatal("spice-only display was not detected")
	}
	if spiceOnly(`<domain><devices><graphics type="vnc" port="5900"></graphics><graphics type="spice" port="5901"></graphics></devices></domain>`) {
		t.Fatal("mixed VNC display was treated as spice-only")
	}
}
