package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithInvalidPagePerVQ(t *testing.T) {
	for _, xmlText := range []string{
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><model type="virtio"/><driver page_per_vq="on"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><driver page_per_vq=" OFF "/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><driver packed="maybe"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><driver name="vhost"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><driver><guest page_per_vq="maybe"/></guest></driver></interface></devices></domain>`,
		`<domain><devices></devices></domain>`,
		`  `,
	} {
		if nicsWithInvalidPagePerVQ(xmlText) != nil {
			t.Fatalf("usable or omitted page_per_vq was marked: %s", xmlText)
		}
	}
	mac := nicsWithInvalidPagePerVQ(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><model type="virtio"/><driver page_per_vq=""/></interface></devices></domain>`)
	if len(mac) != 1 || mac[0].Label != "52:54:00:00:00:91" {
		t.Fatalf("empty page_per_vq was not marked: %#v", mac)
	}
	blank := nicsWithInvalidPagePerVQ(`<domain><devices><interface type="network"><driver page_per_vq="   "/><model type="e1000e"/></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatalf("blank page_per_vq was not marked: %#v", blank)
	}
	kind := nicsWithInvalidPagePerVQ(`<domain><devices><interface type="user"><driver page_per_vq="none"/></interface></devices></domain>`)
	if len(kind) != 1 || kind[0].Label != "user" {
		t.Fatalf("unknown page_per_vq without mac or model was not marked: %#v", kind)
	}
	unnamed := nicsWithInvalidPagePerVQ(`<domain><devices><interface><driver page_per_vq="yes"/></interface></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatalf("switch-like page_per_vq without a label was not marked: %#v", unnamed)
	}
	mixed := nicsWithInvalidPagePerVQ(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><driver page_per_vq="ON"/></interface><interface type="network"><mac address="52:54:00:00:00:92"/><driver page_per_vq="maybe" packed="on"/></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:92" {
		t.Fatalf("one invalid page_per_vq among valid values was not marked: %#v", mixed)
	}
	once := nicsWithInvalidPagePerVQ(`<domain><devices><interface type="bridge"><driver page_per_vq="maybe"/><driver page_per_vq="also"/></interface></devices></domain>`)
	if len(once) != 1 || once[0].Label != "bridge" {
		t.Fatalf("repeated invalid page_per_vq values were marked more than once: %#v", once)
	}
	if nicsWithInvalidPagePerVQ(`<domain><devices><interface type="bridge"><driver page_per_vq="maybe"`) != nil {
		t.Fatal("unreadable domain XML was marked")
	}
	if nicsWithInvalidPagePerVQ(`<domain><devices><hostdev><driver page_per_vq="maybe"/></hostdev></devices></domain>`) != nil {
		t.Fatal("page_per_vq outside an interface was marked")
	}
	if nicsWithInvalidPagePerVQ(`<domain><devices><interface type="bridge"><source><driver page_per_vq="maybe"/></source></interface></devices></domain>`) != nil {
		t.Fatal("page_per_vq outside the interface driver was marked")
	}
	if nicsWithInvalidPagePerVQ(`<domain><iommu model="intel"><driver page_per_vq="maybe"/></iommu><devices><interface type="bridge"><driver name="vhost"/></interface></devices></domain>`) != nil {
		t.Fatal("domain iommu was marked as a NIC page-per-queue switch")
	}
}

func TestVMDetailRendersInvalidNICPagePerVQ(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidNICPagePerVQs": []invalidNICPagePerVQ{{Label: "52:54:00:00:00:91"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnicpagepervq", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡按队列分页", "driver", "page_per_vq", "on", "off", "不显示开关", "不改网卡", "52:54:00:00:00:91", "未写标识", "打包队列"} {
		if !strings.Contains(body, want) {
			t.Fatalf("invalid page_per_vq notice missing %q in %s", want, body)
		}
	}
	if strings.Contains(body, "page_per_vq=\"") || strings.Contains(body, ">none<") || strings.Contains(body, ">maybe<") || strings.Contains(body, ">yes<") {
		t.Fatalf("notice showed the switch: %s", body)
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnicpagepervq", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "没有 page_per_vq 属性") {
		t.Fatalf("empty invalid page_per_vq notice missing quiet hint: %s", rendered.String())
	}
}
