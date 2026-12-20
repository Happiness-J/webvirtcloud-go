package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithInvalidPacked(t *testing.T) {
	for _, xmlText := range []string{
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><model type="virtio"/><driver packed="on"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><driver packed=" OFF "/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><driver ats="maybe"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><driver name="vhost"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><driver><guest packed="maybe"/></guest></driver></interface></devices></domain>`,
		`<domain><devices></devices></domain>`,
		`  `,
	} {
		if nicsWithInvalidPacked(xmlText) != nil {
			t.Fatalf("usable or omitted packed was marked: %s", xmlText)
		}
	}
	mac := nicsWithInvalidPacked(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><model type="virtio"/><driver packed=""/></interface></devices></domain>`)
	if len(mac) != 1 || mac[0].Label != "52:54:00:00:00:91" {
		t.Fatalf("empty packed was not marked: %#v", mac)
	}
	blank := nicsWithInvalidPacked(`<domain><devices><interface type="network"><driver packed="   "/><model type="e1000e"/></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatalf("blank packed was not marked: %#v", blank)
	}
	kind := nicsWithInvalidPacked(`<domain><devices><interface type="user"><driver packed="none"/></interface></devices></domain>`)
	if len(kind) != 1 || kind[0].Label != "user" {
		t.Fatalf("unknown packed without mac or model was not marked: %#v", kind)
	}
	unnamed := nicsWithInvalidPacked(`<domain><devices><interface><driver packed="yes"/></interface></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatalf("switch-like packed without a label was not marked: %#v", unnamed)
	}
	mixed := nicsWithInvalidPacked(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><driver packed="ON"/></interface><interface type="network"><mac address="52:54:00:00:00:92"/><driver packed="maybe" ats="on"/></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:92" {
		t.Fatalf("one invalid packed among valid values was not marked: %#v", mixed)
	}
	once := nicsWithInvalidPacked(`<domain><devices><interface type="bridge"><driver packed="maybe"/><driver packed="also"/></interface></devices></domain>`)
	if len(once) != 1 || once[0].Label != "bridge" {
		t.Fatalf("repeated invalid packed values were marked more than once: %#v", once)
	}
	if nicsWithInvalidPacked(`<domain><devices><interface type="bridge"><driver packed="maybe"`) != nil {
		t.Fatal("unreadable domain XML was marked")
	}
	if nicsWithInvalidPacked(`<domain><devices><hostdev><driver packed="maybe"/></hostdev></devices></domain>`) != nil {
		t.Fatal("packed outside an interface was marked")
	}
	if nicsWithInvalidPacked(`<domain><devices><interface type="bridge"><source><driver packed="maybe"/></source></interface></devices></domain>`) != nil {
		t.Fatal("packed outside the interface driver was marked")
	}
	if nicsWithInvalidPacked(`<domain><iommu model="intel"><driver packed="maybe"/></iommu><devices><interface type="bridge"><driver name="vhost"/></interface></devices></domain>`) != nil {
		t.Fatal("domain iommu was marked as a NIC packed queue switch")
	}
}

func TestVMDetailRendersInvalidNICPacked(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidNICPackeds": []invalidNICPacked{{Label: "52:54:00:00:00:91"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnicpacked", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡打包队列", "driver", "packed", "on", "off", "不显示开关", "不改网卡", "52:54:00:00:00:91", "未写标识", "地址转换"} {
		if !strings.Contains(body, want) {
			t.Fatalf("invalid packed notice missing %q in %s", want, body)
		}
	}
	if strings.Contains(body, "packed=\"") || strings.Contains(body, ">none<") || strings.Contains(body, ">maybe<") || strings.Contains(body, ">yes<") {
		t.Fatalf("notice showed the switch: %s", body)
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnicpacked", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "没有 packed 属性") {
		t.Fatalf("empty invalid packed notice missing quiet hint: %s", rendered.String())
	}
}
