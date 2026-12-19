package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithInvalidHostMergedRx(t *testing.T) {
	for _, xmlText := range []string{
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><model type="virtio"/><driver><host mrg_rxbuf="on"/></driver></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver><host mrg_rxbuf=" OFF "/></driver></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver><host ufo="maybe"/></driver></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><driver name="vhost"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver><guest mrg_rxbuf="maybe"/></driver></interface></devices></domain>`,
		`<domain><devices></devices></domain>`,
		`  `,
	} {
		if nicsWithInvalidHostMergedRx(xmlText) != nil {
			t.Fatalf("usable or omitted host merged receive was marked: %s", xmlText)
		}
	}
	mac := nicsWithInvalidHostMergedRx(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><model type="virtio"/><driver><host mrg_rxbuf=""/></driver></interface></devices></domain>`)
	if len(mac) != 1 || mac[0].Label != "52:54:00:00:00:71" {
		t.Fatalf("empty merged receive was not marked: %#v", mac)
	}
	blank := nicsWithInvalidHostMergedRx(`<domain><devices><interface type="network"><driver><host mrg_rxbuf="   "/></driver><model type="e1000e"/></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatalf("blank merged receive was not marked: %#v", blank)
	}
	kind := nicsWithInvalidHostMergedRx(`<domain><devices><interface type="user"><driver><host mrg_rxbuf="yes"/></driver></interface></devices></domain>`)
	if len(kind) != 1 || kind[0].Label != "user" {
		t.Fatalf("merged receive without mac or model was not marked: %#v", kind)
	}
	unnamed := nicsWithInvalidHostMergedRx(`<domain><devices><interface><driver><host mrg_rxbuf="1"/></driver></interface></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatalf("merged receive without a label was not marked: %#v", unnamed)
	}
	mixed := nicsWithInvalidHostMergedRx(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver><host mrg_rxbuf="off"/></driver></interface><interface type="network"><mac address="52:54:00:00:00:72"/><driver><host mrg_rxbuf="maybe" gso="off"/></driver></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:72" {
		t.Fatalf("one invalid merged receive among valid merged receives was not marked: %#v", mixed)
	}
	once := nicsWithInvalidHostMergedRx(`<domain><devices><interface type="bridge"><driver><host mrg_rxbuf="maybe"/><host mrg_rxbuf="also"/></driver></interface></devices></domain>`)
	if len(once) != 1 || once[0].Label != "bridge" {
		t.Fatalf("repeated invalid merged receive was marked more than once: %#v", once)
	}
	if nicsWithInvalidHostMergedRx(`<domain><devices><interface type="bridge"><driver><host mrg_rxbuf="maybe"`) != nil {
		t.Fatal("unreadable domain XML was marked")
	}
	if nicsWithInvalidHostMergedRx(`<domain><devices><hostdev><driver><host mrg_rxbuf="maybe"/></driver></hostdev></devices></domain>`) != nil {
		t.Fatal("merged receive outside an interface was marked")
	}
	if nicsWithInvalidHostMergedRx(`<domain><devices><interface type="bridge"><source><host mrg_rxbuf="maybe"/></source></interface></devices></domain>`) != nil {
		t.Fatal("merged receive outside driver host was marked")
	}
}

func TestVMDetailRendersInvalidNICHostMergedRx(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidNICHostMergedRxs": []invalidNICHostMergedRx{{Label: "52:54:00:00:00:71"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnichostmrgrxbuf", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡宿主机合并接收", "driver", "host", "mrg_rxbuf", "不是 on 或 off", "不显示开关", "不改网卡", "data-tip", "没有写明网卡宿主机 UDP 分片卸载", "52:54:00:00:00:71", "未写标识"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "maybe") {
		t.Fatal("notice showed the switch as data")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnichostmrgrxbuf", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些网卡已有 driver 的 host，并填写了 mrg_rxbuf") {
		t.Fatal("empty data rendered the invalid notice")
	}
}
