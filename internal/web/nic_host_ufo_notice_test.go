package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithInvalidHostUFO(t *testing.T) {
	for _, xmlText := range []string{
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><model type="virtio"/><driver><host ufo="on"/></driver></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver><host ufo=" OFF "/></driver></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver><host gso="maybe"/></driver></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><driver name="vhost"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver><guest ufo="maybe"/></driver></interface></devices></domain>`,
		`<domain><devices></devices></domain>`,
		`  `,
	} {
		if nicsWithInvalidHostUFO(xmlText) != nil {
			t.Fatalf("usable or omitted host UDP fragmentation offload was marked: %s", xmlText)
		}
	}
	mac := nicsWithInvalidHostUFO(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><model type="virtio"/><driver><host ufo=""/></driver></interface></devices></domain>`)
	if len(mac) != 1 || mac[0].Label != "52:54:00:00:00:71" {
		t.Fatalf("empty UDP fragmentation offload was not marked: %#v", mac)
	}
	blank := nicsWithInvalidHostUFO(`<domain><devices><interface type="network"><driver><host ufo="   "/></driver><model type="e1000e"/></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatalf("blank UDP fragmentation offload was not marked: %#v", blank)
	}
	kind := nicsWithInvalidHostUFO(`<domain><devices><interface type="user"><driver><host ufo="yes"/></driver></interface></devices></domain>`)
	if len(kind) != 1 || kind[0].Label != "user" {
		t.Fatalf("UDP fragmentation offload without mac or model was not marked: %#v", kind)
	}
	unnamed := nicsWithInvalidHostUFO(`<domain><devices><interface><driver><host ufo="1"/></driver></interface></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatalf("UDP fragmentation offload without a label was not marked: %#v", unnamed)
	}
	mixed := nicsWithInvalidHostUFO(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver><host ufo="off"/></driver></interface><interface type="network"><mac address="52:54:00:00:00:72"/><driver><host ufo="maybe" gso="off"/></driver></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:72" {
		t.Fatalf("one invalid UDP fragmentation offload among valid UDP fragmentation offloads was not marked: %#v", mixed)
	}
	once := nicsWithInvalidHostUFO(`<domain><devices><interface type="bridge"><driver><host ufo="maybe"/><host ufo="also"/></driver></interface></devices></domain>`)
	if len(once) != 1 || once[0].Label != "bridge" {
		t.Fatalf("repeated invalid UDP fragmentation offload was marked more than once: %#v", once)
	}
	if nicsWithInvalidHostUFO(`<domain><devices><interface type="bridge"><driver><host ufo="maybe"`) != nil {
		t.Fatal("unreadable domain XML was marked")
	}
	if nicsWithInvalidHostUFO(`<domain><devices><hostdev><driver><host ufo="maybe"/></driver></hostdev></devices></domain>`) != nil {
		t.Fatal("UDP fragmentation offload outside an interface was marked")
	}
	if nicsWithInvalidHostUFO(`<domain><devices><interface type="bridge"><source><host ufo="maybe"/></source></interface></devices></domain>`) != nil {
		t.Fatal("UDP fragmentation offload outside driver host was marked")
	}
}

func TestVMDetailRendersInvalidNICHostUFO(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidNICHostUFOs": []invalidNICHostUFO{{Label: "52:54:00:00:00:71"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnichostufo", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡宿主机 UDP 分片卸载", "driver", "host", "ufo", "不是 on 或 off", "不显示开关", "不改网卡", "data-tip", "没有写明网卡宿主机显式拥塞通知", "52:54:00:00:00:71", "未写标识"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "maybe") {
		t.Fatal("notice showed the switch as data")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnichostufo", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些网卡已有 driver 的 host，并填写了 ufo") {
		t.Fatal("empty data rendered the invalid notice")
	}
}
