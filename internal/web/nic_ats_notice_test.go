package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithInvalidATS(t *testing.T) {
	for _, xmlText := range []string{
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><model type="virtio"/><driver ats="on"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><driver ats=" OFF "/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><driver iommu="maybe"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><driver name="vhost"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><driver><guest ats="maybe"/></guest></driver></interface></devices></domain>`,
		`<domain><devices></devices></domain>`,
		`  `,
	} {
		if nicsWithInvalidATS(xmlText) != nil {
			t.Fatalf("usable or omitted ats was marked: %s", xmlText)
		}
	}
	mac := nicsWithInvalidATS(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><model type="virtio"/><driver ats=""/></interface></devices></domain>`)
	if len(mac) != 1 || mac[0].Label != "52:54:00:00:00:91" {
		t.Fatalf("empty ats was not marked: %#v", mac)
	}
	blank := nicsWithInvalidATS(`<domain><devices><interface type="network"><driver ats="   "/><model type="e1000e"/></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatalf("blank ats was not marked: %#v", blank)
	}
	kind := nicsWithInvalidATS(`<domain><devices><interface type="user"><driver ats="none"/></interface></devices></domain>`)
	if len(kind) != 1 || kind[0].Label != "user" {
		t.Fatalf("unknown ats without mac or model was not marked: %#v", kind)
	}
	unnamed := nicsWithInvalidATS(`<domain><devices><interface><driver ats="yes"/></interface></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatalf("switch-like ats without a label was not marked: %#v", unnamed)
	}
	mixed := nicsWithInvalidATS(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><driver ats="ON"/></interface><interface type="network"><mac address="52:54:00:00:00:92"/><driver ats="maybe" iommu="on"/></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:92" {
		t.Fatalf("one invalid ats among valid values was not marked: %#v", mixed)
	}
	once := nicsWithInvalidATS(`<domain><devices><interface type="bridge"><driver ats="maybe"/><driver ats="also"/></interface></devices></domain>`)
	if len(once) != 1 || once[0].Label != "bridge" {
		t.Fatalf("repeated invalid ats values were marked more than once: %#v", once)
	}
	if nicsWithInvalidATS(`<domain><devices><interface type="bridge"><driver ats="maybe"`) != nil {
		t.Fatal("unreadable domain XML was marked")
	}
	if nicsWithInvalidATS(`<domain><devices><hostdev><driver ats="maybe"/></hostdev></devices></domain>`) != nil {
		t.Fatal("ats outside an interface was marked")
	}
	if nicsWithInvalidATS(`<domain><devices><interface type="bridge"><source><driver ats="maybe"/></source></interface></devices></domain>`) != nil {
		t.Fatal("ats outside the interface driver was marked")
	}
	if nicsWithInvalidATS(`<domain><iommu model="intel"><driver ats="maybe"/></iommu><devices><interface type="bridge"><driver name="vhost"/></interface></devices></domain>`) != nil {
		t.Fatal("domain iommu was marked as a NIC address translation switch")
	}
}

func TestVMDetailRendersInvalidNICATS(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidNICATSs": []invalidNICATS{{Label: "52:54:00:00:00:91"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnicats", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡地址转换", "driver", "ats", "on", "off", "不显示开关", "不改网卡", "52:54:00:00:00:91", "未写标识", "输入输出内存管理"} {
		if !strings.Contains(body, want) {
			t.Fatalf("invalid ats notice missing %q in %s", want, body)
		}
	}
	if strings.Contains(body, "ats=\"") || strings.Contains(body, ">none<") || strings.Contains(body, ">maybe<") || strings.Contains(body, ">yes<") {
		t.Fatalf("notice showed the switch: %s", body)
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnicats", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "没有 ats 属性") {
		t.Fatalf("empty invalid ats notice missing quiet hint: %s", rendered.String())
	}
}
