package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithInvalidGuestUFO(t *testing.T) {
	for _, xmlText := range []string{
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><model type="virtio"/><driver><guest ufo="on"/></driver></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver><guest ufo=" OFF "/></driver></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver><guest ecn="maybe"/></driver></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><driver name="vhost"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver><host ufo="maybe"/></driver></interface></devices></domain>`,
		`<domain><devices></devices></domain>`,
		`  `,
	} {
		if nicsWithInvalidGuestUFO(xmlText) != nil {
			t.Fatalf("usable or omitted guest UDP fragment offload was marked: %s", xmlText)
		}
	}
	mac := nicsWithInvalidGuestUFO(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><model type="virtio"/><driver><guest ufo=""/></driver></interface></devices></domain>`)
	if len(mac) != 1 || mac[0].Label != "52:54:00:00:00:71" {
		t.Fatalf("empty UDP fragment offload was not marked: %#v", mac)
	}
	blank := nicsWithInvalidGuestUFO(`<domain><devices><interface type="network"><driver><guest ufo="   "/></driver><model type="e1000e"/></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatalf("blank UDP fragment offload was not marked: %#v", blank)
	}
	kind := nicsWithInvalidGuestUFO(`<domain><devices><interface type="user"><driver><guest ufo="yes"/></driver></interface></devices></domain>`)
	if len(kind) != 1 || kind[0].Label != "user" {
		t.Fatalf("UDP fragment offload without mac or model was not marked: %#v", kind)
	}
	unnamed := nicsWithInvalidGuestUFO(`<domain><devices><interface><driver><guest ufo="1"/></driver></interface></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatalf("UDP fragment offload without a label was not marked: %#v", unnamed)
	}
	mixed := nicsWithInvalidGuestUFO(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver><guest ufo="off"/></driver></interface><interface type="network"><mac address="52:54:00:00:00:72"/><driver><guest ufo="maybe" gso="off"/></driver></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:72" {
		t.Fatalf("one invalid UDP fragment offload among valid UDP fragment offloads was not marked: %#v", mixed)
	}
	once := nicsWithInvalidGuestUFO(`<domain><devices><interface type="bridge"><driver><guest ufo="maybe"/><guest ufo="also"/></driver></interface></devices></domain>`)
	if len(once) != 1 || once[0].Label != "bridge" {
		t.Fatalf("repeated invalid UDP fragment offload was marked more than once: %#v", once)
	}
	if nicsWithInvalidGuestUFO(`<domain><devices><interface type="bridge"><driver><guest ufo="maybe"`) != nil {
		t.Fatal("unreadable domain XML was marked")
	}
	if nicsWithInvalidGuestUFO(`<domain><devices><hostdev><driver><guest ufo="maybe"/></driver></hostdev></devices></domain>`) != nil {
		t.Fatal("UDP fragment offload outside an interface was marked")
	}
	if nicsWithInvalidGuestUFO(`<domain><devices><interface type="bridge"><source><guest ufo="maybe"/></source></interface></devices></domain>`) != nil {
		t.Fatal("UDP fragment offload outside driver guest was marked")
	}
}

func TestVMDetailRendersInvalidNICGuestUFO(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidNICGuestUFOs": []invalidNICGuestUFO{{Label: "52:54:00:00:00:71"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnicguestufo", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡客户机 UDP 分片卸载", "driver", "guest", "ufo", "不是 on 或 off", "不显示开关", "不改网卡", "data-tip", "没有写明网卡客户机显式拥塞通知", "52:54:00:00:00:71", "未写标识"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "maybe") {
		t.Fatal("notice showed the switch as data")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnicguestufo", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些网卡已有 driver 的 guest，并填写了 ufo") {
		t.Fatal("empty data rendered the invalid notice")
	}
}
