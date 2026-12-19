package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithInvalidHostGSO(t *testing.T) {
	for _, xmlText := range []string{
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><model type="virtio"/><driver><host gso="on"/></driver></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver><host gso=" OFF "/></driver></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver><host csum="maybe"/></driver></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><driver name="vhost"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver><guest gso="maybe"/></driver></interface></devices></domain>`,
		`<domain><devices></devices></domain>`,
		`  `,
	} {
		if nicsWithInvalidHostGSO(xmlText) != nil {
			t.Fatalf("usable or omitted host generic segmentation was marked: %s", xmlText)
		}
	}
	mac := nicsWithInvalidHostGSO(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><model type="virtio"/><driver><host gso=""/></driver></interface></devices></domain>`)
	if len(mac) != 1 || mac[0].Label != "52:54:00:00:00:71" {
		t.Fatalf("empty generic segmentation was not marked: %#v", mac)
	}
	blank := nicsWithInvalidHostGSO(`<domain><devices><interface type="network"><driver><host gso="   "/></driver><model type="e1000e"/></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatalf("blank generic segmentation was not marked: %#v", blank)
	}
	kind := nicsWithInvalidHostGSO(`<domain><devices><interface type="user"><driver><host gso="yes"/></driver></interface></devices></domain>`)
	if len(kind) != 1 || kind[0].Label != "user" {
		t.Fatalf("generic segmentation without mac or model was not marked: %#v", kind)
	}
	unnamed := nicsWithInvalidHostGSO(`<domain><devices><interface><driver><host gso="1"/></driver></interface></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatalf("generic segmentation without a label was not marked: %#v", unnamed)
	}
	mixed := nicsWithInvalidHostGSO(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:71"/><driver><host gso="off"/></driver></interface><interface type="network"><mac address="52:54:00:00:00:72"/><driver><host gso="maybe" csum="off"/></driver></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:72" {
		t.Fatalf("one invalid generic segmentation among valid generic segmentations was not marked: %#v", mixed)
	}
	once := nicsWithInvalidHostGSO(`<domain><devices><interface type="bridge"><driver><host gso="maybe"/><host gso="also"/></driver></interface></devices></domain>`)
	if len(once) != 1 || once[0].Label != "bridge" {
		t.Fatalf("repeated invalid generic segmentation was marked more than once: %#v", once)
	}
	if nicsWithInvalidHostGSO(`<domain><devices><interface type="bridge"><driver><host gso="maybe"`) != nil {
		t.Fatal("unreadable domain XML was marked")
	}
	if nicsWithInvalidHostGSO(`<domain><devices><hostdev><driver><host gso="maybe"/></driver></hostdev></devices></domain>`) != nil {
		t.Fatal("generic segmentation outside an interface was marked")
	}
	if nicsWithInvalidHostGSO(`<domain><devices><interface type="bridge"><source><host gso="maybe"/></source></interface></devices></domain>`) != nil {
		t.Fatal("generic segmentation outside driver host was marked")
	}
}

func TestVMDetailRendersInvalidNICHostGSO(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidNICHostGSOs": []invalidNICHostGSO{{Label: "52:54:00:00:00:71"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnichostgso", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡宿主机通用分段", "driver", "host", "gso", "不是 on 或 off", "不显示开关", "不改网卡", "data-tip", "没有写明网卡宿主机校验和", "52:54:00:00:00:71", "未写标识"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "maybe") {
		t.Fatal("notice showed the switch as data")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnichostgso", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些网卡已有 driver") && strings.Contains(rendered.String(), "但仍没有可用宿主机通用分段") {
		t.Fatal("empty data rendered the invalid notice")
	}
}
