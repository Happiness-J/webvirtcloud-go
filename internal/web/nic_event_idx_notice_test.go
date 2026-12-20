package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithInvalidEventIdx(t *testing.T) {
	for _, xmlText := range []string{
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><model type="virtio"/><driver event_idx="on"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><driver event_idx=" OFF "/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><driver ioeventfd="maybe"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><driver name="vhost"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><driver><guest event_idx="maybe"/></guest></driver></interface></devices></domain>`,
		`<domain><devices></devices></domain>`,
		`  `,
	} {
		if nicsWithInvalidEventIdx(xmlText) != nil {
			t.Fatalf("usable or omitted event_idx was marked: %s", xmlText)
		}
	}
	mac := nicsWithInvalidEventIdx(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><model type="virtio"/><driver event_idx=""/></interface></devices></domain>`)
	if len(mac) != 1 || mac[0].Label != "52:54:00:00:00:91" {
		t.Fatalf("empty event_idx was not marked: %#v", mac)
	}
	blank := nicsWithInvalidEventIdx(`<domain><devices><interface type="network"><driver event_idx="   "/><model type="e1000e"/></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatalf("blank event_idx was not marked: %#v", blank)
	}
	kind := nicsWithInvalidEventIdx(`<domain><devices><interface type="user"><driver event_idx="none"/></interface></devices></domain>`)
	if len(kind) != 1 || kind[0].Label != "user" {
		t.Fatalf("unknown event_idx without mac or model was not marked: %#v", kind)
	}
	unnamed := nicsWithInvalidEventIdx(`<domain><devices><interface><driver event_idx="yes"/></interface></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatalf("switch-like event_idx without a label was not marked: %#v", unnamed)
	}
	mixed := nicsWithInvalidEventIdx(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><driver event_idx="ON"/></interface><interface type="network"><mac address="52:54:00:00:00:92"/><driver event_idx="maybe" ioeventfd="on"/></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:92" {
		t.Fatalf("one invalid event_idx among valid values was not marked: %#v", mixed)
	}
	once := nicsWithInvalidEventIdx(`<domain><devices><interface type="bridge"><driver event_idx="maybe"/><driver event_idx="also"/></interface></devices></domain>`)
	if len(once) != 1 || once[0].Label != "bridge" {
		t.Fatalf("repeated invalid event_idx values were marked more than once: %#v", once)
	}
	if nicsWithInvalidEventIdx(`<domain><devices><interface type="bridge"><driver event_idx="maybe"`) != nil {
		t.Fatal("unreadable domain XML was marked")
	}
	if nicsWithInvalidEventIdx(`<domain><devices><hostdev><driver event_idx="maybe"/></hostdev></devices></domain>`) != nil {
		t.Fatal("event_idx outside an interface was marked")
	}
	if nicsWithInvalidEventIdx(`<domain><devices><interface type="bridge"><source><driver event_idx="maybe"/></source></interface></devices></domain>`) != nil {
		t.Fatal("event_idx outside the interface driver was marked")
	}
}

func TestVMDetailRendersInvalidNICEventIdx(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidNICEventIdxs": []invalidNICEventIdx{{Label: "52:54:00:00:00:91"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidniceventidx", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡事件索引", "driver", "event_idx", "on", "off", "不显示开关", "不改网卡", "52:54:00:00:00:91", "未写标识", "事件文件描述符", "事件索引"} {
		if !strings.Contains(body, want) {
			t.Fatalf("invalid event_idx notice missing %q in %s", want, body)
		}
	}
	if strings.Contains(body, "event_idx=\"") || strings.Contains(body, ">none<") || strings.Contains(body, ">maybe<") || strings.Contains(body, ">yes<") {
		t.Fatalf("notice showed the switch: %s", body)
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidniceventidx", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "没有 event_idx 属性") {
		t.Fatalf("empty invalid event_idx notice missing quiet hint: %s", rendered.String())
	}
}
