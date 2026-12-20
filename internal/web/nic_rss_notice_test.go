package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithInvalidRSS(t *testing.T) {
	for _, xmlText := range []string{
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><model type="virtio"/><driver rss="on"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver rss=" OFF "/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver><guest ufo="maybe"/></driver></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><driver name="vhost"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver rss_hash_report="maybe"/></interface></devices></domain>`,
		`<domain><devices></devices></domain>`,
		`  `,
	} {
		if nicsWithInvalidRSS(xmlText) != nil {
			t.Fatalf("usable or omitted receive-side scaling was marked: %s", xmlText)
		}
	}
	mac := nicsWithInvalidRSS(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><model type="virtio"/><driver rss=""/></interface></devices></domain>`)
	if len(mac) != 1 || mac[0].Label != "52:54:00:00:00:71" {
		t.Fatalf("empty receive-side scaling was not marked: %#v", mac)
	}
	blank := nicsWithInvalidRSS(`<domain><devices><interface type="network"><driver rss="   "/><model type="e1000e"/></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatalf("blank receive-side scaling was not marked: %#v", blank)
	}
	kind := nicsWithInvalidRSS(`<domain><devices><interface type="user"><driver rss="yes"/></interface></devices></domain>`)
	if len(kind) != 1 || kind[0].Label != "user" {
		t.Fatalf("receive-side scaling without mac or model was not marked: %#v", kind)
	}
	unnamed := nicsWithInvalidRSS(`<domain><devices><interface><driver rss="1"/></interface></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatalf("receive-side scaling without a label was not marked: %#v", unnamed)
	}
	mixed := nicsWithInvalidRSS(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver rss="off"/></interface><interface type="network"><mac address="52:54:00:00:00:72"/><driver rss="maybe" queues="2"/></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:72" {
		t.Fatalf("one invalid receive-side scaling among valid receive-side scaling was not marked: %#v", mixed)
	}
	once := nicsWithInvalidRSS(`<domain><devices><interface type="bridge"><driver rss="maybe"/><driver rss="also"/></interface></devices></domain>`)
	if len(once) != 1 || once[0].Label != "bridge" {
		t.Fatalf("repeated invalid receive-side scaling was marked more than once: %#v", once)
	}
	if nicsWithInvalidRSS(`<domain><devices><interface type="bridge"><driver rss="maybe"`) != nil {
		t.Fatal("unreadable domain XML was marked")
	}
	if nicsWithInvalidRSS(`<domain><devices><hostdev><driver rss="maybe"/></hostdev></devices></domain>`) != nil {
		t.Fatal("receive-side scaling outside an interface was marked")
	}
	if nicsWithInvalidRSS(`<domain><devices><interface type="bridge"><source><driver rss="maybe"/></source></interface></devices></domain>`) != nil {
		t.Fatal("receive-side scaling outside the interface driver was marked")
	}
}

func TestVMDetailRendersInvalidNICRSS(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidNICRSSes": []invalidNICRSS{{Label: "52:54:00:00:00:71"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnicrss", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡接收扩展", "driver", "rss", "不是 on 或 off", "不显示开关", "不改网卡", "52:54:00:00:00:71", "未写标识", "客户机 UDP 分片卸载"} {
		if !strings.Contains(body, want) {
			t.Fatalf("invalid receive-side scaling notice missing %q in %s", want, body)
		}
	}
	if strings.Contains(body, "rss=\"") || strings.Contains(body, ">maybe<") || strings.Contains(body, ">yes<") {
		t.Fatalf("notice showed the switch: %s", body)
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnicrss", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "没有 rss 属性") {
		t.Fatalf("empty invalid receive-side scaling notice missing quiet hint: %s", rendered.String())
	}
}
