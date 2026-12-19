package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithInvalidHostTSO4(t *testing.T) {
	for _, xmlText := range []string{
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><model type="virtio"/><driver><host tso4="on"/></driver></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver><host tso4=" OFF "/></driver></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver><host gso="maybe"/></driver></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><driver name="vhost"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver><guest tso4="maybe"/></driver></interface></devices></domain>`,
		`<domain><devices></devices></domain>`,
		`  `,
	} {
		if nicsWithInvalidHostTSO4(xmlText) != nil {
			t.Fatalf("usable or omitted host IPv4 segmentation was marked: %s", xmlText)
		}
	}
	mac := nicsWithInvalidHostTSO4(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><model type="virtio"/><driver><host tso4=""/></driver></interface></devices></domain>`)
	if len(mac) != 1 || mac[0].Label != "52:54:00:00:00:71" {
		t.Fatalf("empty IPv4 segmentation was not marked: %#v", mac)
	}
	blank := nicsWithInvalidHostTSO4(`<domain><devices><interface type="network"><driver><host tso4="   "/></driver><model type="e1000e"/></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatalf("blank IPv4 segmentation was not marked: %#v", blank)
	}
	kind := nicsWithInvalidHostTSO4(`<domain><devices><interface type="user"><driver><host tso4="yes"/></driver></interface></devices></domain>`)
	if len(kind) != 1 || kind[0].Label != "user" {
		t.Fatalf("IPv4 segmentation without mac or model was not marked: %#v", kind)
	}
	unnamed := nicsWithInvalidHostTSO4(`<domain><devices><interface><driver><host tso4="1"/></driver></interface></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatalf("IPv4 segmentation without a label was not marked: %#v", unnamed)
	}
	mixed := nicsWithInvalidHostTSO4(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver><host tso4="off"/></driver></interface><interface type="network"><mac address="52:54:00:00:00:72"/><driver><host tso4="maybe" gso="off"/></driver></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:72" {
		t.Fatalf("one invalid IPv4 segmentation among valid IPv4 segmentations was not marked: %#v", mixed)
	}
	once := nicsWithInvalidHostTSO4(`<domain><devices><interface type="bridge"><driver><host tso4="maybe"/><host tso4="also"/></driver></interface></devices></domain>`)
	if len(once) != 1 || once[0].Label != "bridge" {
		t.Fatalf("repeated invalid IPv4 segmentation was marked more than once: %#v", once)
	}
	if nicsWithInvalidHostTSO4(`<domain><devices><interface type="bridge"><driver><host tso4="maybe"`) != nil {
		t.Fatal("unreadable domain XML was marked")
	}
	if nicsWithInvalidHostTSO4(`<domain><devices><hostdev><driver><host tso4="maybe"/></driver></hostdev></devices></domain>`) != nil {
		t.Fatal("IPv4 segmentation outside an interface was marked")
	}
	if nicsWithInvalidHostTSO4(`<domain><devices><interface type="bridge"><source><host tso4="maybe"/></source></interface></devices></domain>`) != nil {
		t.Fatal("IPv4 segmentation outside driver host was marked")
	}
}

func TestVMDetailRendersInvalidNICHostTSO4(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidNICHostTSO4s": []invalidNICHostTSO4{{Label: "52:54:00:00:00:71"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnichtso4", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡宿主机 IPv4 分段", "driver", "host", "tso4", "不是 on 或 off", "不显示开关", "不改网卡", "data-tip", "没有写明网卡宿主机通用分段", "52:54:00:00:00:71", "未写标识"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "maybe") {
		t.Fatal("notice showed the switch as data")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnichtso4", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些网卡已有 driver") && strings.Contains(rendered.String(), "但仍没有可用宿主机 IPv4 分段") {
		t.Fatal("empty data rendered the invalid notice")
	}
}
