package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithInvalidBootOrder(t *testing.T) {
	if nicsWithInvalidBootOrder(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an interface was marked")
	}
	if nicsWithInvalidBootOrder(`<domain><devices><interface type="bridge"><mac address="52:54:00:11:22:33"/><model type="virtio"/></interface></devices></domain>`) != nil {
		t.Fatal("omitted boot element was marked")
	}
	if nicsWithInvalidBootOrder(`<domain><devices><interface type="bridge"><mac address="52:54:00:11:22:33"/><boot order="1"/></interface></devices></domain>`) != nil {
		t.Fatal("positive boot order was marked")
	}
	empty := nicsWithInvalidBootOrder(`<domain><devices><interface type="bridge"><mac address="52:54:00:11:22:33"/><model type="virtio"/><boot order=""/></interface></devices></domain>`)
	if len(empty) != 1 || empty[0].Label != "52:54:00:11:22:33" {
		t.Fatalf("empty order = %+v", empty)
	}
	blank := nicsWithInvalidBootOrder(`<domain><devices><interface type="network"><model type="e1000e"/><boot order="  "/></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatalf("blank order = %+v", blank)
	}
	for _, value := range []string{"0", "01", "first", "-1", " 2 ", "+3"} {
		got := nicsWithInvalidBootOrder(`<domain><devices><interface type="bridge"><boot order="` + value + `"/></interface></devices></domain>`)
		if len(got) != 1 || got[0].Label != "bridge" {
			t.Fatalf("invalid order %q = %+v", value, got)
		}
		if strings.Contains(got[0].Label, value) {
			t.Fatalf("label leaked order %q", value)
		}
	}
	unnamed := nicsWithInvalidBootOrder(`<domain><devices><interface><boot order=""/></interface></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := nicsWithInvalidBootOrder(`<domain><devices><interface type="bridge"><mac address="52:54:00:aa:bb:cc"/><boot order="1"/></interface><interface type="network"><model type="virtio"/></interface><interface type="ethernet"><boot order="no"/></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "ethernet" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if nicsWithInvalidBootOrder(`<domain><devices><interface type="bridge"><model type="virtio"/></interface><disk device="disk"><boot order=""/></disk></devices></domain>`) != nil {
		t.Fatal("a disk boot order was treated as a NIC")
	}
	if nicsWithInvalidBootOrder(`<domain><interface type="bridge"><boot order=""/></interface></domain>`) != nil {
		t.Fatal("interface outside devices was marked")
	}
	if nicsWithInvalidBootOrder("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if nicsWithInvalidBootOrder("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingNICBootOrder(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingNICBootOrders": []missingNICBootOrder{{Label: "52:54:00:11:22:33"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnicbootorder", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡启动顺序", "boot", "order", "正整数", "不改网卡", "data-tip", "没有写明网卡型号", "52:54:00:11:22:33", "未写标识"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnicbootorder", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些网卡已填写 boot") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "网卡启动顺序已是正整数，没有填写 boot，没有网卡，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
