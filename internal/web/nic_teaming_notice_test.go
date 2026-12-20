package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithInvalidTeaming(t *testing.T) {
	for _, xmlText := range []string{
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><model type="virtio"/><teaming type="persistent"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><teaming type=" TRANSIENT " persistent="ua-nic.1"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><driver name="maybe"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><driver name="qemu"/></interface></devices></domain>`,
		`<domain><devices><interface type="bridge"><source><teaming type="maybe"/></source></interface></devices></domain>`,
		`<domain><devices></devices></domain>`,
		`  `,
	} {
		if nicsWithInvalidTeaming(xmlText) != nil {
			t.Fatalf("usable or omitted teaming was marked: %s", xmlText)
		}
	}
	mac := nicsWithInvalidTeaming(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><model type="virtio"/><teaming type=""/></interface></devices></domain>`)
	if len(mac) != 1 || mac[0].Label != "52:54:00:00:00:91" {
		t.Fatalf("empty teaming was not marked: %#v", mac)
	}
	blank := nicsWithInvalidTeaming(`<domain><devices><interface type="network"><teaming type="   "/><model type="e1000e"/></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatalf("blank teaming was not marked: %#v", blank)
	}
	kind := nicsWithInvalidTeaming(`<domain><devices><interface type="user"><teaming type="maybe"/></interface></devices></domain>`)
	if len(kind) != 1 || kind[0].Label != "user" {
		t.Fatalf("unknown teaming without mac or model was not marked: %#v", kind)
	}
	unnamed := nicsWithInvalidTeaming(`<domain><devices><interface><teaming type="transient" persistent=""/></interface></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatalf("transient teaming without an alias was not marked: %#v", unnamed)
	}
	extra := nicsWithInvalidTeaming(`<domain><devices><interface type="bridge"><teaming type="persistent" persistent="ua-nic.1"/></interface></devices></domain>`)
	if len(extra) != 1 || extra[0].Label != "bridge" {
		t.Fatalf("persistent teaming with an alias was not marked: %#v", extra)
	}
	spaced := nicsWithInvalidTeaming(`<domain><devices><interface type="direct"><teaming type="transient" persistent=" ua-nic "/></interface></devices></domain>`)
	if len(spaced) != 1 || spaced[0].Label != "direct" {
		t.Fatalf("spaced teaming alias was not marked: %#v", spaced)
	}
	mixed := nicsWithInvalidTeaming(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:91"/><teaming type="persistent"/></interface><interface type="network"><mac address="52:54:00:00:00:92"/><teaming type="maybe" name="qemu"/></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:92" {
		t.Fatalf("one invalid teaming among valid values was not marked: %#v", mixed)
	}
	once := nicsWithInvalidTeaming(`<domain><devices><interface type="bridge"><teaming type="maybe"/><teaming type="other"/></interface></devices></domain>`)
	if len(once) != 1 || once[0].Label != "bridge" {
		t.Fatalf("repeated invalid teaming was marked more than once: %#v", once)
	}
	if nicsWithInvalidTeaming(`<domain><devices><interface type="bridge"><teaming type="maybe"`) != nil {
		t.Fatal("unreadable domain XML was marked")
	}
	if nicsWithInvalidTeaming(`<domain><devices><hostdev type="pci"><teaming type="maybe"/></hostdev></devices></domain>`) != nil {
		t.Fatal("teaming outside an interface was marked")
	}
	if nicsWithInvalidTeaming(`<domain><teaming type="maybe"/><devices><interface type="bridge"><teaming type="persistent"/></interface></devices></domain>`) != nil {
		t.Fatal("domain teaming was marked as a NIC")
	}
}

func TestVMDetailRendersInvalidNICTeaming(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidNICTeamings": []invalidNICTeaming{{Label: "52:54:00:00:00:91"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnicteaming", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡组队", "teaming", "persistent", "transient", "不显示别名", "不改网卡", "52:54:00:00:00:91", "未写标识", "驱动名称"} {
		if !strings.Contains(body, want) {
			t.Fatalf("invalid teaming notice missing %q in %s", want, body)
		}
	}
	if strings.Contains(body, "ua-nic") || strings.Contains(body, "persistent=\"") {
		t.Fatalf("notice showed the alias: %s", body)
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidnicteaming", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "没有 teaming 元素") {
		t.Fatalf("empty invalid teaming notice missing quiet hint: %s", rendered.String())
	}
}
