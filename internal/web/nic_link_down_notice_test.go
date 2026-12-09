package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithLinkDown(t *testing.T) {
	if nicsWithLinkDown(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an interface was marked")
	}
	down := nicsWithLinkDown(`<domain><devices><interface type="bridge"><mac address="52:54:00:AA:BB:CC"></mac><model type="virtio"></model><link state="down"></link></interface></devices></domain>`)
	if len(down) != 1 || down[0].MAC != "52:54:00:aa:bb:cc" || down[0].Model != "virtio" {
		t.Fatal("interface with link down was not marked")
	}
	upper := nicsWithLinkDown(`<domain><devices><interface type="network"><model type="e1000"></model><link state=" DOWN "></link></interface></devices></domain>`)
	if len(upper) != 1 || upper[0].MAC != "" || upper[0].Model != "e1000" {
		t.Fatal("uppercase link down was not marked")
	}
	if nicsWithLinkDown(`<domain><devices><interface type="network"><mac address="52:54:00:00:00:01"></mac><model type="virtio"></model></interface></devices></domain>`) != nil {
		t.Fatal("interface without a link state was marked")
	}
	if nicsWithLinkDown(`<domain><devices><interface type="network"><model type="virtio"></model><link state="up"></link></interface></devices></domain>`) != nil {
		t.Fatal("link up was marked")
	}
	if nicsWithLinkDown(`<domain><devices><interface type="network"><model type="virtio"></model><link state="  "></link></interface></devices></domain>`) != nil {
		t.Fatal("blank link state was marked")
	}
	mixed := nicsWithLinkDown(`<domain><devices><interface type="network"><mac address="52:54:00:00:00:02"></mac><link state="up"></link></interface><interface type="bridge"><mac address="52:54:00:00:00:03"></mac><model type="rtl8139"></model><link state="down"></link></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].MAC != "52:54:00:00:00:03" || mixed[0].Model != "rtl8139" {
		t.Fatal("one down link among other links was not marked")
	}
	if nicsWithLinkDown("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if nicsWithLinkDown("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersNICLinkDown(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"LinkDownNICs": []linkDownNIC{{MAC: "52:54:00:aa:bb:cc", Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "linkdownnics", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡链路状态", "down", "不改链路", "data-tip", "网卡链路没有写明开启", "52:54:00:aa:bb:cc", "virtio", "未写 MAC"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "linkdownnics", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些网卡把 link state 写成了 down") {
		t.Fatal("empty data rendered the down notice")
	}
}
