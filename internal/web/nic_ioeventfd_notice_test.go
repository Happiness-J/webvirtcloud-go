package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithInvalidIOEventFD(t *testing.T) {
	for _, xmlText := range []string{
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><model type="virtio"/><driver ioeventfd="on"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><driver ioeventfd=" OFF "/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><driver txmode="maybe"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><driver name="vhost"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><driver><guest ioeventfd="maybe"/></guest></driver></interface></devices></domain>`,
		`<domain><devices></devices></domain>`,
		`  `,
	} {
		if nicsWithInvalidIOEventFD(xmlText) != nil {
			t.Fatalf("usable or omitted ioeventfd was marked: %s", xmlText)
		}
	}
	mac := nicsWithInvalidIOEventFD(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><model type="virtio"/><driver ioeventfd=""/></interface></devices></domain>`)
	if len(mac) != 1 || mac[0].Label != "52:54:00:00:00:91" {
		t.Fatalf("empty ioeventfd was not marked: %#v", mac)
	}
	blank := nicsWithInvalidIOEventFD(`<domain><devices><interface type="network"><driver ioeventfd="   "/><model type="e1000e"/></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatalf("blank ioeventfd was not marked: %#v", blank)
	}
	kind := nicsWithInvalidIOEventFD(`<domain><devices><interface type="user"><driver ioeventfd="none"/></interface></devices></domain>`)
	if len(kind) != 1 || kind[0].Label != "user" {
		t.Fatalf("unknown ioeventfd without mac or model was not marked: %#v", kind)
	}
	unnamed := nicsWithInvalidIOEventFD(`<domain><devices><interface><driver ioeventfd="yes"/></interface></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatalf("switch-like ioeventfd without a label was not marked: %#v", unnamed)
	}
	mixed := nicsWithInvalidIOEventFD(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><driver ioeventfd="ON"/></interface><interface type="network"><mac address="52:54:00:00:00:92"/><driver ioeventfd="maybe" txmode="iothread"/></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:92" {
		t.Fatalf("one invalid ioeventfd among valid values was not marked: %#v", mixed)
	}
	once := nicsWithInvalidIOEventFD(`<domain><devices><interface type="bridge"><driver ioeventfd="maybe"/><driver ioeventfd="also"/></interface></devices></domain>`)
	if len(once) != 1 || once[0].Label != "bridge" {
		t.Fatalf("repeated invalid ioeventfd values were marked more than once: %#v", once)
	}
	if nicsWithInvalidIOEventFD(`<domain><devices><interface type="bridge"><driver ioeventfd="maybe"`) != nil {
		t.Fatal("unreadable domain XML was marked")
	}
	if nicsWithInvalidIOEventFD(`<domain><devices><hostdev><driver ioeventfd="maybe"/></hostdev></devices></domain>`) != nil {
		t.Fatal("ioeventfd outside an interface was marked")
	}
	if nicsWithInvalidIOEventFD(`<domain><devices><interface type="bridge"><source><driver ioeventfd="maybe"/></source></interface></devices></domain>`) != nil {
		t.Fatal("ioeventfd outside the interface driver was marked")
	}
}

func TestVMDetailRendersInvalidNICIOEventFD(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidNICIOEventFDs": []invalidNICIOEventFD{{Label: "52:54:00:00:00:91"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnicioeventfd", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡事件文件描述符", "driver", "ioeventfd", "on", "off", "不显示开关", "不改网卡", "52:54:00:00:00:91", "未写标识", "发送模式", "事件文件描述符"} {
		if !strings.Contains(body, want) {
			t.Fatalf("invalid ioeventfd notice missing %q in %s", want, body)
		}
	}
	if strings.Contains(body, "ioeventfd=\"") || strings.Contains(body, ">none<") || strings.Contains(body, ">maybe<") || strings.Contains(body, ">yes<") {
		t.Fatalf("notice showed the switch: %s", body)
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnicioeventfd", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "没有 ioeventfd 属性") {
		t.Fatalf("empty invalid ioeventfd notice missing quiet hint: %s", rendered.String())
	}
}
