package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithInvalidTargetManaged(t *testing.T) {
	for _, xmlText := range []string{
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><model type="virtio"/><target dev="vnet0" managed="yes"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><target dev="vnet0" managed=" NO "/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><target dev="vnet0"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><target dev="vnet0"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><source><target managed="maybe"/></source></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><teaming type="persistent"/></interface></devices></domain>`,
		`<domain><devices></devices></domain>`,
		`  `,
	} {
		if nicsWithInvalidTargetManaged(xmlText) != nil {
			t.Fatalf("usable or omitted managed was marked: %s", xmlText)
		}
	}
	mac := nicsWithInvalidTargetManaged(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><model type="virtio"/><target dev="vnet0" managed=""/></interface></devices></domain>`)
	if len(mac) != 1 || mac[0].Label != "52:54:00:00:00:91" {
		t.Fatalf("empty managed was not marked: %#v", mac)
	}
	blank := nicsWithInvalidTargetManaged(`<domain><devices><interface type="network"><target managed="   "/><model type="e1000e"/></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatalf("blank managed was not marked: %#v", blank)
	}
	kind := nicsWithInvalidTargetManaged(`<domain><devices><interface type="user"><target managed="maybe"/></interface></devices></domain>`)
	if len(kind) != 1 || kind[0].Label != "user" {
		t.Fatalf("unknown managed without mac or model was not marked: %#v", kind)
	}
	mixed := nicsWithInvalidTargetManaged(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><target managed="yes"/></interface><interface type="network"><mac address="52:54:00:00:00:92"/><target managed="maybe" dev="vnet1"/></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:92" {
		t.Fatalf("one invalid managed among valid values was not marked: %#v", mixed)
	}
	once := nicsWithInvalidTargetManaged(`<domain><devices><interface type="bridge"><target managed="maybe"/><target managed="other"/></interface></devices></domain>`)
	if len(once) != 1 || once[0].Label != "bridge" {
		t.Fatalf("repeated invalid managed was marked more than once: %#v", once)
	}
	if nicsWithInvalidTargetManaged(`<domain><devices><interface type="bridge"><target managed="maybe"`) != nil {
		t.Fatal("unreadable domain XML was marked")
	}
	if nicsWithInvalidTargetManaged(`<domain><devices><hostdev type="pci"><source><target managed="maybe"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("managed outside an interface was marked")
	}
	if nicsWithInvalidTargetManaged(`<domain><target managed="maybe"/><devices><interface type="bridge"><target dev="vnet0" managed="yes"/></interface></devices></domain>`) != nil {
		t.Fatal("domain target was marked as a NIC")
	}
	if strings.Contains(strings.Join([]string{
		nicsWithInvalidTargetManaged(`<domain><devices><interface type="bridge"><target dev="vnet0" managed="maybe"/></interface></devices></domain>`)[0].Label,
	}, ""), "vnet0") {
		t.Fatal("notice label showed the target device")
	}
}

func TestVMDetailRendersInvalidNICTargetManaged(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidNICTargetManaged": []invalidNICTargetManaged{{Label: "52:54:00:00:00:91"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnictargetmanaged", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡目标托管", "managed", "yes", "no", "不显示开关", "不改网卡", "52:54:00:00:00:91", "未写标识", "网卡组队", "没有写明网卡目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("invalid target managed notice missing %q in %s", want, body)
		}
	}
	if strings.Contains(body, "vnet0") || strings.Contains(body, "managed="+`"maybe"`) {
		t.Fatalf("notice showed the switch: %s", body)
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnictargetmanaged", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "没有 managed 属性") {
		t.Fatalf("empty invalid target managed notice missing quiet hint: %s", rendered.String())
	}
}
