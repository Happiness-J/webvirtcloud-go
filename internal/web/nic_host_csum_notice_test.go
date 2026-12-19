package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithInvalidHostChecksum(t *testing.T) {
	for _, xmlText := range []string{
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><model type="virtio"/><driver><host csum="on"/></driver></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver><host csum=" OFF "/></driver></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver><host gso="maybe"/></driver></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><driver name="vhost"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver><guest csum="maybe"/></driver></interface></devices></domain>`,
		`<domain><devices></devices></domain>`,
		`  `,
	} {
		if nicsWithInvalidHostChecksum(xmlText) != nil {
			t.Fatalf("usable or omitted host checksum was marked: %s", xmlText)
		}
	}
	mac := nicsWithInvalidHostChecksum(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><model type="virtio"/><driver><host csum=""/></driver></interface></devices></domain>`)
	if len(mac) != 1 || mac[0].Label != "52:54:00:00:00:71" {
		t.Fatalf("empty checksum was not marked: %#v", mac)
	}
	blank := nicsWithInvalidHostChecksum(`<domain><devices><interface type="network"><driver><host csum="   "/></driver><model type="e1000e"/></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatalf("blank checksum was not marked: %#v", blank)
	}
	kind := nicsWithInvalidHostChecksum(`<domain><devices><interface type="user"><driver><host csum="yes"/></driver></interface></devices></domain>`)
	if len(kind) != 1 || kind[0].Label != "user" {
		t.Fatalf("checksum without mac or model was not marked: %#v", kind)
	}
	unnamed := nicsWithInvalidHostChecksum(`<domain><devices><interface><driver><host csum="1"/></driver></interface></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatalf("checksum without a label was not marked: %#v", unnamed)
	}
	mixed := nicsWithInvalidHostChecksum(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver><host csum="off"/></driver></interface><interface type="network"><mac address="52:54:00:00:00:72"/><driver><host csum="maybe" gso="off"/></driver></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:72" {
		t.Fatalf("one invalid checksum among valid checksums was not marked: %#v", mixed)
	}
	once := nicsWithInvalidHostChecksum(`<domain><devices><interface type="bridge"><driver><host csum="maybe"/><host csum="also"/></driver></interface></devices></domain>`)
	if len(once) != 1 || once[0].Label != "bridge" {
		t.Fatalf("repeated invalid checksum was marked more than once: %#v", once)
	}
	if nicsWithInvalidHostChecksum(`<domain><devices><interface type="bridge"><driver><host csum="maybe"`) != nil {
		t.Fatal("unreadable domain XML was marked")
	}
	if nicsWithInvalidHostChecksum(`<domain><devices><hostdev><driver><host csum="maybe"/></driver></hostdev></devices></domain>`) != nil {
		t.Fatal("checksum outside an interface was marked")
	}
	if nicsWithInvalidHostChecksum(`<domain><devices><interface type="bridge"><source><host csum="maybe"/></source></interface></devices></domain>`) != nil {
		t.Fatal("checksum outside driver host was marked")
	}
}

func TestVMDetailRendersInvalidNICHostChecksum(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidNICHostChecksums": []invalidNICHostChecksum{{Label: "52:54:00:00:00:71"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnichostcsum", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡宿主机校验和", "driver", "host", "csum", "不是 on 或 off", "不显示开关", "不改网卡", "data-tip", "没有关闭卸载", "52:54:00:00:00:71", "未写标识"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "maybe") {
		t.Fatal("notice showed the switch as data")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnichostcsum", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些网卡已有 driver") && strings.Contains(rendered.String(), "但仍没有可用宿主机校验和") {
		t.Fatal("empty data rendered the invalid notice")
	}
}
