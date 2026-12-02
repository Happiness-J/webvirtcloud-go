package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithoutTrustedGuestRx(t *testing.T) {
	xmlText := `
	<domain><devices>
		<interface type="bridge"><mac address="52:54:00:AA:BB:CC"/><model type="virtio"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:04"/><model type="virtio"/><driver trustGuestRxFilters="yes"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:05"/><model type="e1000"/><driver trustGuestRxFilters="no"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:06"/><model type="virtio"/><driver trustGuestRxFilters=" YES " rss="on" host_mtu="1500"/></interface>
		<interface type="network"><model type="rtl8139"><driver trustGuestRxFilters="yes"/></model></interface>
		<interface type="network"><mac address="52:54:00:00:00:07"/><model type="virtio"/><driver trustGuestRxFilters="  "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:08"/><model type="virtio"/><driver trustGuestRxFilters="maybe"/></interface>
	</devices></domain>`
	got := nicsWithoutTrustedGuestRx(xmlText)
	want := []untrustedGuestRxNIC{
		{MAC: "52:54:00:aa:bb:cc"},
		{MAC: "52:54:00:00:00:05"},
		{MAC: ""},
		{MAC: "52:54:00:00:00:07"},
		{MAC: "52:54:00:00:00:08"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("item %d = %#v, want %#v", i, got[i], want[i])
		}
	}
	if nicsWithoutTrustedGuestRx(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:01"/><driver trustGuestRxFilters="Yes"/></interface></devices></domain>`) != nil {
		t.Fatal("trust yes was marked")
	}
	if nicsWithoutTrustedGuestRx(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("a guest without a NIC was marked")
	}
	if nicsWithoutTrustedGuestRx(`<domain></domain>`) != nil {
		t.Fatal("missing devices were marked")
	}
	if nicsWithoutTrustedGuestRx("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if nicsWithoutTrustedGuestRx("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersUntrustedGuestRx(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"UntrustedGuestRxNICs": []untrustedGuestRxNIC{{MAC: "52:54:00:11:22:33"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "trustguestrx", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"网卡没有信任客户机过滤", "52:54:00:11:22:33", "未写 MAC", "不改网卡", "data-tip", "trustGuestRxFilters", "接收过滤", "接收扩展", "主机侧 MTU"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "trustguestrx", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已写成 yes") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
