package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithInvalidIOMMU(t *testing.T) {
	for _, xmlText := range []string{
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><model type="virtio"/><driver iommu="on"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><driver iommu=" OFF "/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><driver event_idx="maybe"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><driver name="vhost"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><driver><guest iommu="maybe"/></guest></driver></interface></devices></domain>`,
		`<domain><devices></devices></domain>`,
		`  `,
	} {
		if nicsWithInvalidIOMMU(xmlText) != nil {
			t.Fatalf("usable or omitted iommu was marked: %s", xmlText)
		}
	}
	mac := nicsWithInvalidIOMMU(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><model type="virtio"/><driver iommu=""/></interface></devices></domain>`)
	if len(mac) != 1 || mac[0].Label != "52:54:00:00:00:91" {
		t.Fatalf("empty iommu was not marked: %#v", mac)
	}
	blank := nicsWithInvalidIOMMU(`<domain><devices><interface type="network"><driver iommu="   "/><model type="e1000e"/></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatalf("blank iommu was not marked: %#v", blank)
	}
	kind := nicsWithInvalidIOMMU(`<domain><devices><interface type="user"><driver iommu="none"/></interface></devices></domain>`)
	if len(kind) != 1 || kind[0].Label != "user" {
		t.Fatalf("unknown iommu without mac or model was not marked: %#v", kind)
	}
	unnamed := nicsWithInvalidIOMMU(`<domain><devices><interface><driver iommu="yes"/></interface></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatalf("switch-like iommu without a label was not marked: %#v", unnamed)
	}
	mixed := nicsWithInvalidIOMMU(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><driver iommu="ON"/></interface><interface type="network"><mac address="52:54:00:00:00:92"/><driver iommu="maybe" event_idx="on"/></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:92" {
		t.Fatalf("one invalid iommu among valid values was not marked: %#v", mixed)
	}
	once := nicsWithInvalidIOMMU(`<domain><devices><interface type="bridge"><driver iommu="maybe"/><driver iommu="also"/></interface></devices></domain>`)
	if len(once) != 1 || once[0].Label != "bridge" {
		t.Fatalf("repeated invalid iommu values were marked more than once: %#v", once)
	}
	if nicsWithInvalidIOMMU(`<domain><devices><interface type="bridge"><driver iommu="maybe"`) != nil {
		t.Fatal("unreadable domain XML was marked")
	}
	if nicsWithInvalidIOMMU(`<domain><devices><hostdev><driver iommu="maybe"/></hostdev></devices></domain>`) != nil {
		t.Fatal("iommu outside an interface was marked")
	}
	if nicsWithInvalidIOMMU(`<domain><devices><interface type="bridge"><source><driver iommu="maybe"/></source></interface></devices></domain>`) != nil {
		t.Fatal("iommu outside the interface driver was marked")
	}
	if nicsWithInvalidIOMMU(`<domain><iommu model="intel"><driver iommu="maybe"/></iommu><devices><interface type="bridge"><driver name="vhost"/></interface></devices></domain>`) != nil {
		t.Fatal("domain iommu was marked as a NIC switch")
	}
}

func TestVMDetailRendersInvalidNICIOMMU(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidNICIOMMUs": []invalidNICIOMMU{{Label: "52:54:00:00:00:91"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidniciommu", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡输入输出内存管理", "driver", "iommu", "on", "off", "不显示开关", "不改网卡", "52:54:00:00:00:91", "未写标识", "事件索引", "地址翻译"} {
		if !strings.Contains(body, want) {
			t.Fatalf("invalid iommu notice missing %q in %s", want, body)
		}
	}
	if strings.Contains(body, "iommu=\"") || strings.Contains(body, ">none<") || strings.Contains(body, ">maybe<") || strings.Contains(body, ">yes<") {
		t.Fatalf("notice showed the switch: %s", body)
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidniciommu", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "没有 iommu 属性") {
		t.Fatalf("empty invalid iommu notice missing quiet hint: %s", rendered.String())
	}
}
