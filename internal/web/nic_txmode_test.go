package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithoutTxMode(t *testing.T) {
	xmlText := `
	<domain><devices>
		<interface type="bridge"><mac address="52:54:00:AA:BB:CC"/><model type="virtio"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:04"/><model type="virtio"/><driver txmode="iothread"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:05"/><model type="e1000"/><driver txmode="timer" tx_queue_size="256"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:06"/><model type="virtio"/><driver txmode="  " queues="2"/></interface>
		<interface type="network"><model type="rtl8139"><driver txmode="iothread"/></model></interface>
		<interface type="network"><mac address="52:54:00:00:00:07"/><model type="virtio"/><driver rx_queue_size="256" host_offload="off"/></interface>
	</devices></domain>`
	got := nicsWithoutTxMode(xmlText)
	want := []blankTxModeNIC{
		{MAC: "52:54:00:aa:bb:cc"},
		{MAC: "52:54:00:00:00:06"},
		{MAC: ""},
		{MAC: "52:54:00:00:00:07"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("item %d = %#v, want %#v", i, got[i], want[i])
		}
	}
	if nicsWithoutTxMode(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:01"/><driver txmode="timer"/></interface></devices></domain>`) != nil {
		t.Fatal("a filled txmode was marked")
	}
	if nicsWithoutTxMode(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("a guest without a NIC was marked")
	}
	if nicsWithoutTxMode(`<domain></domain>`) != nil {
		t.Fatal("missing devices were marked")
	}
	if nicsWithoutTxMode("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if nicsWithoutTxMode("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersBlankTxMode(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"BlankTxModeNICs": []blankTxModeNIC{{MAC: "52:54:00:11:22:33"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blanktxmode", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"网卡没有写明发送模式", "52:54:00:11:22:33", "未写 MAC", "不改网卡", "data-tip", "txmode", "队列深度", "卸载", "接收队列深度"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blanktxmode", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已填写") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
