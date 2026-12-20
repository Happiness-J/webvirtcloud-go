package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithInvalidTXMode(t *testing.T) {
	for _, xmlText := range []string{
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:81"/><model type="virtio"/><driver txmode="iothread"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:81"/><driver txmode=" timer "/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:81"/><driver tx_queue_size="maybe"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><driver name="vhost"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><driver><guest txmode="maybe"/></guest></driver></interface></devices></domain>`,
		`<domain><devices></devices></domain>`,
		`  `,
	} {
		if nicsWithInvalidTXMode(xmlText) != nil {
			t.Fatalf("usable or omitted txmode was marked: %s", xmlText)
		}
	}
	mac := nicsWithInvalidTXMode(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:81"/><model type="virtio"/><driver txmode=""/></interface></devices></domain>`)
	if len(mac) != 1 || mac[0].Label != "52:54:00:00:00:81" {
		t.Fatalf("empty txmode was not marked: %#v", mac)
	}
	blank := nicsWithInvalidTXMode(`<domain><devices><interface type="network"><driver txmode="   "/><model type="e1000e"/></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatalf("blank txmode was not marked: %#v", blank)
	}
	kind := nicsWithInvalidTXMode(`<domain><devices><interface type="user"><driver txmode="none"/></interface></devices></domain>`)
	if len(kind) != 1 || kind[0].Label != "user" {
		t.Fatalf("unknown txmode without mac or model was not marked: %#v", kind)
	}
	unnamed := nicsWithInvalidTXMode(`<domain><devices><interface><driver txmode="on"/></interface></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatalf("switch-like txmode without a label was not marked: %#v", unnamed)
	}
	mixed := nicsWithInvalidTXMode(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:81"/><driver txmode="IOTHREAD"/></interface><interface type="network"><mac address="52:54:00:00:00:82"/><driver txmode="burst" tx_queue_size="256"/></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:82" {
		t.Fatalf("one invalid txmode among valid txmodes was not marked: %#v", mixed)
	}
	once := nicsWithInvalidTXMode(`<domain><devices><interface type="bridge"><driver txmode="maybe"/><driver txmode="also"/></interface></devices></domain>`)
	if len(once) != 1 || once[0].Label != "bridge" {
		t.Fatalf("repeated invalid txmodes were marked more than once: %#v", once)
	}
	if nicsWithInvalidTXMode(`<domain><devices><interface type="bridge"><driver txmode="maybe"`) != nil {
		t.Fatal("unreadable domain XML was marked")
	}
	if nicsWithInvalidTXMode(`<domain><devices><hostdev><driver txmode="maybe"/></hostdev></devices></domain>`) != nil {
		t.Fatal("txmode outside an interface was marked")
	}
	if nicsWithInvalidTXMode(`<domain><devices><interface type="bridge"><source><driver txmode="maybe"/></source></interface></devices></domain>`) != nil {
		t.Fatal("txmode outside the interface driver was marked")
	}
}

func TestVMDetailRendersInvalidNICTXMode(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidNICTXModes": []invalidNICTXMode{{Label: "52:54:00:00:00:81"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnictxmode", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡发送模式", "driver", "txmode", "iothread", "timer", "不显示模式", "不改网卡", "52:54:00:00:00:81", "未写标识", "发送队列大小", "发送模式"} {
		if !strings.Contains(body, want) {
			t.Fatalf("invalid txmode notice missing %q in %s", want, body)
		}
	}
	if strings.Contains(body, "txmode=\"") || strings.Contains(body, ">none<") || strings.Contains(body, ">burst<") || strings.Contains(body, ">on<") {
		t.Fatalf("notice showed the mode: %s", body)
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnictxmode", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "没有 txmode 属性") {
		t.Fatalf("empty invalid txmode notice missing quiet hint: %s", rendered.String())
	}
}
