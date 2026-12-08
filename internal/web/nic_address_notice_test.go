package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithoutAddress(t *testing.T) {
	if nicsWithoutAddress(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a NIC was marked")
	}
	missing := nicsWithoutAddress(`<domain><devices><interface type="bridge"><model type="virtio"></model></interface></devices></domain>`)
	if len(missing) != 1 || missing[0].Label != "bridge · virtio" {
		t.Fatalf("NIC without a MAC was not marked: %#v", missing)
	}
	blank := nicsWithoutAddress(`<domain><devices><interface type="network"><mac address="  "></mac><model type="e1000e"></model></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "network · e1000e" {
		t.Fatal("blank MAC was not marked")
	}
	plain := nicsWithoutAddress(`<domain><devices><interface></interface></devices></domain>`)
	if len(plain) != 1 || plain[0].Label != "网卡 1" {
		t.Fatalf("unnamed NIC label = %#v", plain)
	}
	if nicsWithoutAddress(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:01"></mac></interface></devices></domain>`) != nil {
		t.Fatal("NIC with a MAC was marked")
	}
	mixed := nicsWithoutAddress(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:01"></mac><model type="virtio"></model></interface><interface type="user"></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "user" {
		t.Fatal("one unset MAC among addressed NICs was not marked")
	}
	if nicsWithoutAddress("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if nicsWithoutAddress("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingNICAddress(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingNICAddress": []missingNICAddress{{Label: "bridge · virtio"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnicaddress", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡地址", "mac", "address", "不改网卡", "data-tip", "没有写明网卡型号", "没有写明网卡连接类型", "bridge · virtio"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnicaddress", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些网卡没有填写 mac address") {
		t.Fatal("empty data rendered the missing notice")
	}
}
