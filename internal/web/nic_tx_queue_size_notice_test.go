package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithInvalidTXQueueSize(t *testing.T) {
	for _, xmlText := range []string{
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:81"/><model type="virtio"/><driver tx_queue_size="1"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:81"/><driver tx_queue_size=" 8 "/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:81"/><driver rss_hash_report="maybe"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><driver name="vhost"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><driver><guest tx_queue_size="maybe"/></guest></driver></interface></devices></domain>`,
		`<domain><devices></devices></domain>`,
		`  `,
	} {
		if nicsWithInvalidTXQueueSize(xmlText) != nil {
			t.Fatalf("usable or omitted tx queue size was marked: %s", xmlText)
		}
	}
	mac := nicsWithInvalidTXQueueSize(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:81"/><model type="virtio"/><driver tx_queue_size=""/></interface></devices></domain>`)
	if len(mac) != 1 || mac[0].Label != "52:54:00:00:00:81" {
		t.Fatalf("empty tx queue size was not marked: %#v", mac)
	}
	blank := nicsWithInvalidTXQueueSize(`<domain><devices><interface type="network"><driver tx_queue_size="   "/><model type="e1000e"/></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatalf("blank tx queue size was not marked: %#v", blank)
	}
	kind := nicsWithInvalidTXQueueSize(`<domain><devices><interface type="user"><driver tx_queue_size="0"/></interface></devices></domain>`)
	if len(kind) != 1 || kind[0].Label != "user" {
		t.Fatalf("zero tx queue size without mac or model was not marked: %#v", kind)
	}
	unnamed := nicsWithInvalidTXQueueSize(`<domain><devices><interface><driver tx_queue_size="-1"/></interface></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatalf("signed tx queue size without a label was not marked: %#v", unnamed)
	}
	fraction := nicsWithInvalidTXQueueSize(`<domain><devices><interface type="bridge"><driver tx_queue_size="1.5"/></interface></devices></domain>`)
	if len(fraction) != 1 || fraction[0].Label != "bridge" {
		t.Fatalf("fractional tx queue size was not marked: %#v", fraction)
	}
	mixed := nicsWithInvalidTXQueueSize(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:81"/><driver tx_queue_size="2"/></interface><interface type="network"><mac address="52:54:00:00:00:82"/><driver tx_queue_size="none" rss_hash_report="on"/></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:82" {
		t.Fatalf("one invalid tx queue size among valid tx queue sizes was not marked: %#v", mixed)
	}
	once := nicsWithInvalidTXQueueSize(`<domain><devices><interface type="bridge"><driver tx_queue_size="maybe"/><driver tx_queue_size="also"/></interface></devices></domain>`)
	if len(once) != 1 || once[0].Label != "bridge" {
		t.Fatalf("repeated invalid tx queue sizes were marked more than once: %#v", once)
	}
	if nicsWithInvalidTXQueueSize(`<domain><devices><interface type="bridge"><driver tx_queue_size="maybe"`) != nil {
		t.Fatal("unreadable domain XML was marked")
	}
	if nicsWithInvalidTXQueueSize(`<domain><devices><hostdev><driver tx_queue_size="maybe"/></hostdev></devices></domain>`) != nil {
		t.Fatal("tx queue size outside an interface was marked")
	}
	if nicsWithInvalidTXQueueSize(`<domain><devices><interface type="bridge"><source><driver tx_queue_size="maybe"/></source></interface></devices></domain>`) != nil {
		t.Fatal("tx queue size outside the interface driver was marked")
	}
}

func TestVMDetailRendersInvalidNICTXQueueSize(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidNICTXQueueSizes": []invalidNICTXQueueSize{{Label: "52:54:00:00:00:81"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnictxqueuesize", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡发送队列大小", "driver", "tx_queue_size", "不是正整数", "不显示数量", "不改网卡", "52:54:00:00:00:81", "未写标识", "接收队列大小", "发送队列深度"} {
		if !strings.Contains(body, want) {
			t.Fatalf("invalid tx queue size notice missing %q in %s", want, body)
		}
	}
	if strings.Contains(body, "tx_queue_size=\"") || strings.Contains(body, ">none<") || strings.Contains(body, ">0<") || strings.Contains(body, ">1.5<") {
		t.Fatalf("notice showed the size: %s", body)
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnictxqueuesize", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "没有 tx_queue_size 属性") {
		t.Fatalf("empty invalid tx queue size notice missing quiet hint: %s", rendered.String())
	}
}
