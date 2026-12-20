package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithInvalidHashReport(t *testing.T) {
	for _, xmlText := range []string{
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><model type="virtio"/><driver rss_hash_report="on"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver rss_hash_report=" OFF "/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver rss="maybe"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><driver name="vhost"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><driver><guest rss_hash_report="maybe"/></guest></driver></interface></devices></domain>`,
		`<domain><devices></devices></domain>`,
		`  `,
	} {
		if nicsWithInvalidHashReport(xmlText) != nil {
			t.Fatalf("usable or omitted hash report was marked: %s", xmlText)
		}
	}
	mac := nicsWithInvalidHashReport(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><model type="virtio"/><driver rss_hash_report=""/></interface></devices></domain>`)
	if len(mac) != 1 || mac[0].Label != "52:54:00:00:00:71" {
		t.Fatalf("empty hash report was not marked: %#v", mac)
	}
	blank := nicsWithInvalidHashReport(`<domain><devices><interface type="network"><driver rss_hash_report="   "/><model type="e1000e"/></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatalf("blank hash report was not marked: %#v", blank)
	}
	kind := nicsWithInvalidHashReport(`<domain><devices><interface type="user"><driver rss_hash_report="yes"/></interface></devices></domain>`)
	if len(kind) != 1 || kind[0].Label != "user" {
		t.Fatalf("hash report without mac or model was not marked: %#v", kind)
	}
	unnamed := nicsWithInvalidHashReport(`<domain><devices><interface><driver rss_hash_report="1"/></interface></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatalf("hash report without a label was not marked: %#v", unnamed)
	}
	mixed := nicsWithInvalidHashReport(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver rss_hash_report="off"/></interface><interface type="network"><mac address="52:54:00:00:00:72"/><driver rss_hash_report="maybe" rss="on"/></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:72" {
		t.Fatalf("one invalid hash report among valid hash reports was not marked: %#v", mixed)
	}
	once := nicsWithInvalidHashReport(`<domain><devices><interface type="bridge"><driver rss_hash_report="maybe"/><driver rss_hash_report="also"/></interface></devices></domain>`)
	if len(once) != 1 || once[0].Label != "bridge" {
		t.Fatalf("repeated invalid hash report was marked more than once: %#v", once)
	}
	if nicsWithInvalidHashReport(`<domain><devices><interface type="bridge"><driver rss_hash_report="maybe"`) != nil {
		t.Fatal("unreadable domain XML was marked")
	}
	if nicsWithInvalidHashReport(`<domain><devices><hostdev><driver rss_hash_report="maybe"/></hostdev></devices></domain>`) != nil {
		t.Fatal("hash report outside an interface was marked")
	}
	if nicsWithInvalidHashReport(`<domain><devices><interface type="bridge"><source><driver rss_hash_report="maybe"/></source></interface></devices></domain>`) != nil {
		t.Fatal("hash report outside the interface driver was marked")
	}
}

func TestVMDetailRendersInvalidNICHashReport(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidNICHashReports": []invalidNICHashReport{{Label: "52:54:00:00:00:71"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnichashreport", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡哈希上报", "driver", "rss_hash_report", "不是 on 或 off", "不显示开关", "不改网卡", "52:54:00:00:00:71", "未写标识", "接收扩展"} {
		if !strings.Contains(body, want) {
			t.Fatalf("invalid hash report notice missing %q in %s", want, body)
		}
	}
	if strings.Contains(body, "rss_hash_report=\"") || strings.Contains(body, ">maybe<") || strings.Contains(body, ">yes<") {
		t.Fatalf("notice showed the switch: %s", body)
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnichashreport", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "没有 rss_hash_report 属性") {
		t.Fatalf("empty invalid hash report notice missing quiet hint: %s", rendered.String())
	}
}
