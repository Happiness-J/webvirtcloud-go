package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithInvalidHostECN(t *testing.T) {
	for _, xmlText := range []string{
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><model type="virtio"/><driver><host ecn="on"/></driver></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver><host ecn=" OFF "/></driver></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver><host gso="maybe"/></driver></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><driver name="vhost"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver><guest ecn="maybe"/></driver></interface></devices></domain>`,
		`<domain><devices></devices></domain>`,
		`  `,
	} {
		if nicsWithInvalidHostECN(xmlText) != nil {
			t.Fatalf("usable or omitted host explicit congestion notification was marked: %s", xmlText)
		}
	}
	mac := nicsWithInvalidHostECN(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><model type="virtio"/><driver><host ecn=""/></driver></interface></devices></domain>`)
	if len(mac) != 1 || mac[0].Label != "52:54:00:00:00:71" {
		t.Fatalf("empty explicit congestion notification was not marked: %#v", mac)
	}
	blank := nicsWithInvalidHostECN(`<domain><devices><interface type="network"><driver><host ecn="   "/></driver><model type="e1000e"/></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatalf("blank explicit congestion notification was not marked: %#v", blank)
	}
	kind := nicsWithInvalidHostECN(`<domain><devices><interface type="user"><driver><host ecn="yes"/></driver></interface></devices></domain>`)
	if len(kind) != 1 || kind[0].Label != "user" {
		t.Fatalf("explicit congestion notification without mac or model was not marked: %#v", kind)
	}
	unnamed := nicsWithInvalidHostECN(`<domain><devices><interface><driver><host ecn="1"/></driver></interface></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatalf("explicit congestion notification without a label was not marked: %#v", unnamed)
	}
	mixed := nicsWithInvalidHostECN(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver><host ecn="off"/></driver></interface><interface type="network"><mac address="52:54:00:00:00:72"/><driver><host ecn="maybe" gso="off"/></driver></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:72" {
		t.Fatalf("one invalid explicit congestion notification among valid explicit congestion notifications was not marked: %#v", mixed)
	}
	once := nicsWithInvalidHostECN(`<domain><devices><interface type="bridge"><driver><host ecn="maybe"/><host ecn="also"/></driver></interface></devices></domain>`)
	if len(once) != 1 || once[0].Label != "bridge" {
		t.Fatalf("repeated invalid explicit congestion notification was marked more than once: %#v", once)
	}
	if nicsWithInvalidHostECN(`<domain><devices><interface type="bridge"><driver><host ecn="maybe"`) != nil {
		t.Fatal("unreadable domain XML was marked")
	}
	if nicsWithInvalidHostECN(`<domain><devices><hostdev><driver><host ecn="maybe"/></driver></hostdev></devices></domain>`) != nil {
		t.Fatal("explicit congestion notification outside an interface was marked")
	}
	if nicsWithInvalidHostECN(`<domain><devices><interface type="bridge"><source><host ecn="maybe"/></source></interface></devices></domain>`) != nil {
		t.Fatal("explicit congestion notification outside driver host was marked")
	}
}

func TestVMDetailRendersInvalidNICHostECN(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidNICHostECNs": []invalidNICHostECN{{Label: "52:54:00:00:00:71"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnichostecn", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡宿主机显式拥塞通知", "driver", "host", "ecn", "不是 on 或 off", "不显示开关", "不改网卡", "data-tip", "没有写明网卡宿主机 IPv6 分段", "52:54:00:00:00:71", "未写标识"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "maybe") {
		t.Fatal("notice showed the switch as data")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnichostecn", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些网卡已有 driver") && strings.Contains(rendered.String(), "但仍没有可用宿主机显式拥塞通知") {
		t.Fatal("empty data rendered the invalid notice")
	}
}
