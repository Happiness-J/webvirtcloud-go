package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithoutBackendDomain(t *testing.T) {
	for _, xmlText := range []string{
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><model type="virtio"/><backenddomain name="guest/helper"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><backenddomain name=" helper "/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><target managed="yes"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><source><backenddomain name=""/></source></interface></devices></domain>`,
		`<domain><devices><disk device="disk"><backenddomain name=""></backenddomain><target dev="vda"></target></disk></devices></domain>`,
		`<domain><devices></devices></domain>`,
		`  `,
	} {
		if nicsWithoutBackendDomain(xmlText) != nil {
			t.Fatalf("named or omitted backend domain was marked: %s", xmlText)
		}
	}
	mac := nicsWithoutBackendDomain(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><model type="virtio"/><backenddomain name=""/></interface></devices></domain>`)
	if len(mac) != 1 || mac[0].Label != "52:54:00:00:00:91" {
		t.Fatalf("empty name was not marked: %#v", mac)
	}
	blank := nicsWithoutBackendDomain(`<domain><devices><interface type="network"><backenddomain name="   "/><model type="e1000e"/></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatalf("blank name was not marked: %#v", blank)
	}
	kind := nicsWithoutBackendDomain(`<domain><devices><interface type="user"><backenddomain></backenddomain></interface></devices></domain>`)
	if len(kind) != 1 || kind[0].Label != "user" {
		t.Fatalf("omitted name without mac or model was not marked: %#v", kind)
	}
	mixed := nicsWithoutBackendDomain(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><backenddomain name="guest/helper"/></interface><interface type="network"><mac address="52:54:00:00:00:92"/><target managed="yes"/><backenddomain name=""/></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:92" {
		t.Fatalf("one empty name among named domains was not marked: %#v", mixed)
	}
	once := nicsWithoutBackendDomain(`<domain><devices><interface type="bridge"><backenddomain name=""/><backenddomain name="  "/></interface></devices></domain>`)
	if len(once) != 1 || once[0].Label != "bridge" {
		t.Fatalf("repeated empty names were marked more than once: %#v", once)
	}
	if nicsWithoutBackendDomain(`<domain><devices><interface type="bridge"><backenddomain name=""`) != nil {
		t.Fatal("unreadable domain XML was marked")
	}
	if nicsWithoutBackendDomain(`<domain><backenddomain name=""/><devices><interface type="bridge"><backenddomain name="guest/helper"/></interface></devices></domain>`) != nil {
		t.Fatal("domain backend domain was marked as a NIC")
	}
	if strings.Contains(strings.Join([]string{
		nicsWithoutBackendDomain(`<domain><devices><interface type="bridge"><backenddomain name="guest/helper extra"/><backenddomain name=""/></interface></devices></domain>`)[0].Label,
	}, ""), "guest/helper") {
		t.Fatal("notice label showed a backend domain name")
	}
}

func TestVMDetailRendersMissingNICBackendDomain(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingNICBackendDomains": []missingNICBackendDomain{{Label: "52:54:00:00:00:91"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnicbackenddomain", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡后端域", "backenddomain", "不显示名称", "不改网卡", "52:54:00:00:00:91", "未写标识", "网卡目标托管", "没有写明磁盘后端域"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing NIC backend domain notice missing %q in %s", want, body)
		}
	}
	if strings.Contains(body, "guest/helper") || strings.Contains(body, "name=") {
		t.Fatalf("notice showed a backend domain name: %s", body)
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnicbackenddomain", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "没有该元素") {
		t.Fatalf("empty missing NIC backend domain notice missing quiet hint: %s", rendered.String())
	}
}
