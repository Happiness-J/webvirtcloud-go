package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithInvalidQueues(t *testing.T) {
	for _, xmlText := range []string{
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:81"/><model type="virtio"/><driver queues="1"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:81"/><driver queues=" 8 "/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:81"/><driver rss_hash_report="maybe"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><driver name="vhost"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><driver><guest queues="maybe"/></guest></driver></interface></devices></domain>`,
		`<domain><devices></devices></domain>`,
		`  `,
	} {
		if nicsWithInvalidQueues(xmlText) != nil {
			t.Fatalf("usable or omitted queues were marked: %s", xmlText)
		}
	}
	mac := nicsWithInvalidQueues(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:81"/><model type="virtio"/><driver queues=""/></interface></devices></domain>`)
	if len(mac) != 1 || mac[0].Label != "52:54:00:00:00:81" {
		t.Fatalf("empty queues were not marked: %#v", mac)
	}
	blank := nicsWithInvalidQueues(`<domain><devices><interface type="network"><driver queues="   "/><model type="e1000e"/></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatalf("blank queues were not marked: %#v", blank)
	}
	kind := nicsWithInvalidQueues(`<domain><devices><interface type="user"><driver queues="0"/></interface></devices></domain>`)
	if len(kind) != 1 || kind[0].Label != "user" {
		t.Fatalf("zero queues without mac or model were not marked: %#v", kind)
	}
	unnamed := nicsWithInvalidQueues(`<domain><devices><interface><driver queues="-1"/></interface></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatalf("signed queues without a label were not marked: %#v", unnamed)
	}
	fraction := nicsWithInvalidQueues(`<domain><devices><interface type="bridge"><driver queues="1.5"/></interface></devices></domain>`)
	if len(fraction) != 1 || fraction[0].Label != "bridge" {
		t.Fatalf("fractional queues were not marked: %#v", fraction)
	}
	mixed := nicsWithInvalidQueues(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:81"/><driver queues="2"/></interface><interface type="network"><mac address="52:54:00:00:00:82"/><driver queues="none" rss_hash_report="on"/></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:82" {
		t.Fatalf("one invalid queue count among valid queue counts was not marked: %#v", mixed)
	}
	once := nicsWithInvalidQueues(`<domain><devices><interface type="bridge"><driver queues="maybe"/><driver queues="also"/></interface></devices></domain>`)
	if len(once) != 1 || once[0].Label != "bridge" {
		t.Fatalf("repeated invalid queues were marked more than once: %#v", once)
	}
	if nicsWithInvalidQueues(`<domain><devices><interface type="bridge"><driver queues="maybe"`) != nil {
		t.Fatal("unreadable domain XML was marked")
	}
	if nicsWithInvalidQueues(`<domain><devices><hostdev><driver queues="maybe"/></hostdev></devices></domain>`) != nil {
		t.Fatal("queues outside an interface were marked")
	}
	if nicsWithInvalidQueues(`<domain><devices><interface type="bridge"><source><driver queues="maybe"/></source></interface></devices></domain>`) != nil {
		t.Fatal("queues outside the interface driver were marked")
	}
}

func TestVMDetailRendersInvalidNICQueues(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidNICQueues": []invalidNICQueues{{Label: "52:54:00:00:00:81"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnicqueues", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡队列数", "driver", "queues", "不是正整数", "不显示数量", "不改网卡", "52:54:00:00:00:81", "未写标识", "哈希上报"} {
		if !strings.Contains(body, want) {
			t.Fatalf("invalid queues notice missing %q in %s", want, body)
		}
	}
	if strings.Contains(body, "queues=\"") || strings.Contains(body, ">none<") || strings.Contains(body, ">0<") || strings.Contains(body, ">1.5<") {
		t.Fatalf("notice showed the count: %s", body)
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnicqueues", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "没有 queues 属性") {
		t.Fatalf("empty invalid queues notice missing quiet hint: %s", rendered.String())
	}
}
