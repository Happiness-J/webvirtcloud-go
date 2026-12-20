package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithInvalidDriverName(t *testing.T) {
	for _, xmlText := range []string{
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><model type="virtio"/><driver name="qemu"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><driver name=" VHOST "/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><driver page_per_vq="maybe"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><driver page_per_vq="on"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><driver><guest name="vfio"/></guest></driver></interface></devices></domain>`,
		`<domain><devices></devices></domain>`,
		`  `,
	} {
		if nicsWithInvalidDriverName(xmlText) != nil {
			t.Fatalf("usable or omitted driver name was marked: %s", xmlText)
		}
	}
	mac := nicsWithInvalidDriverName(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><model type="virtio"/><driver name=""/></interface></devices></domain>`)
	if len(mac) != 1 || mac[0].Label != "52:54:00:00:00:91" {
		t.Fatalf("empty driver name was not marked: %#v", mac)
	}
	blank := nicsWithInvalidDriverName(`<domain><devices><interface type="network"><driver name="   "/><model type="e1000e"/></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatalf("blank driver name was not marked: %#v", blank)
	}
	kind := nicsWithInvalidDriverName(`<domain><devices><interface type="user"><driver name="vfio"/></interface></devices></domain>`)
	if len(kind) != 1 || kind[0].Label != "user" {
		t.Fatalf("unknown driver name without mac or model was not marked: %#v", kind)
	}
	unnamed := nicsWithInvalidDriverName(`<domain><devices><interface><driver name="tap"/></interface></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatalf("unusable driver name without a label was not marked: %#v", unnamed)
	}
	mixed := nicsWithInvalidDriverName(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><driver name="QEMU"/></interface><interface type="network"><mac address="52:54:00:00:00:92"/><driver name="vfio" page_per_vq="on"/></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:92" {
		t.Fatalf("one invalid driver name among valid values was not marked: %#v", mixed)
	}
	once := nicsWithInvalidDriverName(`<domain><devices><interface type="bridge"><driver name="vfio"/><driver name="tap"/></interface></devices></domain>`)
	if len(once) != 1 || once[0].Label != "bridge" {
		t.Fatalf("repeated invalid driver names were marked more than once: %#v", once)
	}
	if nicsWithInvalidDriverName(`<domain><devices><interface type="bridge"><driver name="vfio"`) != nil {
		t.Fatal("unreadable domain XML was marked")
	}
	if nicsWithInvalidDriverName(`<domain><devices><hostdev><driver name="vfio"/></hostdev></devices></domain>`) != nil {
		t.Fatal("driver name outside an interface was marked")
	}
	if nicsWithInvalidDriverName(`<domain><devices><interface type="bridge"><source><driver name="vfio"/></source></interface></devices></domain>`) != nil {
		t.Fatal("driver name outside the interface driver was marked")
	}
	if nicsWithInvalidDriverName(`<domain><iommu model="intel"><driver name="vfio"/></iommu><devices><interface type="bridge"><driver name="vhost"/></interface></devices></domain>`) != nil {
		t.Fatal("domain iommu was marked as a NIC driver name")
	}
}

func TestVMDetailRendersInvalidNICDriverName(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidNICDriverNames": []invalidNICDriverName{{Label: "52:54:00:00:00:91"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnicdrivername", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡驱动名称", "driver", "name", "qemu", "vhost", "不显示名称", "不改网卡", "52:54:00:00:00:91", "未写标识", "按队列分页"} {
		if !strings.Contains(body, want) {
			t.Fatalf("invalid driver name notice missing %q in %s", want, body)
		}
	}
	if strings.Contains(body, "name=\"") || strings.Contains(body, ">vfio<") || strings.Contains(body, ">tap<") {
		t.Fatalf("notice showed the name: %s", body)
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnicdrivername", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "没有 name 属性") {
		t.Fatalf("empty invalid driver name notice missing quiet hint: %s", rendered.String())
	}
}
