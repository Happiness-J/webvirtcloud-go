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
	if !strings.Contains(body, "/console/host_1/spice-desk/spice.vv") ||
		!strings.Contains(body, "/console/host_1/spice-desk/spice") ||
		strings.Contains(body, ">VNC 控制台<") {
		t.Fatalf("spice links missing or VNC still offered:\n%s", body)
	}
	if !strings.Contains(body, "不渲染桌面") || strings.Contains(body, "网页里显示 SPICE 画面") {
		t.Fatalf("spice page claimed an in-browser display:\n%s", body)
	}
	for _, want := range []string{"网页不能显示 SPICE 画面", "LGPL-3.0", "QUIC", "sudo apt install virt-viewer", "remote-viewer", "delete-this-file=1", "不是一次性令牌", "不进面板日志"} {
		if !strings.Contains(body, want) {
			t.Fatalf("spice guide missing %q", want)
		}
	}
	if strings.Contains(body, "浏览器里也能打开 SPICE") || strings.Contains(body, "本页可以显示 SPICE") {
		t.Fatalf("guide claimed an in-browser SPICE client:\n%s", body)
	}
}

func TestVMDetailSPICEGuideMatchesState(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	render := func(state string, spiceOnly bool) string {
		t.Helper()
		page := pageData{Title: "desk", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
			"Host":           store.Host{ID: "host_1"},
			"VM":             "spice-desk",
			"SPICEOnly":      spiceOnly,
			"Detail":         libvirt.DomainDetail{Domain: libvirt.Domain{State: state}},
			"Video":          videoDevice{},
			"MaxMemoryBytes": uint64(1024),
			"Balloon":        balloonView{},
			"Boot":           bootInventory{},
		}}
		var rendered strings.Builder
		if err := templates["vm_detail"].ExecuteTemplate(&rendered, "base", page); err != nil {
			t.Fatal(err)
		}
		return rendered.String()
	}
	stopped := render("shut off", true)
	for _, want := range []string{"虚拟机未运行", "不能下载 SPICE 连接文件", "virt-xml", "没有一键切换"} {
		if !strings.Contains(stopped, want) {
			t.Fatalf("stopped spice guide missing %q", want)
		}
	}
	if strings.Contains(stopped, "sudo apt install virt-viewer") || strings.Contains(stopped, "/spice.vv") || strings.Contains(stopped, "本页同时有 VNC") {
		t.Fatalf("stopped VM still offered a SPICE download guide:\n%s", stopped)
	}
	vnc := render("running", false)
	if !strings.Contains(vnc, ">VNC 控制台<") || strings.Contains(vnc, "网页不能显示 SPICE 画面") {
		t.Fatalf("running VNC page borrowed the SPICE guide:\n%s", vnc)
	}
	if strings.Contains(vnc, "sudo apt install virt-viewer") {
		t.Fatalf("VNC page offered the SPICE install steps:\n%s", vnc)
	}
}

func TestVMDetailSPICEGuideHidesDownloadWithoutConsoleAccess(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "desk", CSRF: "csrf", User: &store.User{Role: "viewer"}, Data: map[string]any{
		"Host":           store.Host{ID: "host_1"},
		"VM":             "spice-desk",
		"SPICEOnly":      true,
		"ConsoleAllowed": false,
		"Detail":         libvirt.DomainDetail{Domain: libvirt.Domain{State: "running"}},
		"Video":          videoDevice{},
		"MaxMemoryBytes": uint64(1024),
		"Balloon":        balloonView{},
		"Boot":           bootInventory{},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, forbidden := range []string{"点本页「下载 SPICE 连接文件」", "/spice.vv", ">SPICE 代理<", "sudo apt install virt-viewer"} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("viewer without console access was told to download SPICE: %s", forbidden)
		}
	}
	if !strings.Contains(body, "没有这台虚拟机的桌面授权") || !strings.Contains(body, "不渲染桌面") {
		t.Fatalf("viewer spice guide missing the access explanation:\n%s", body)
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
