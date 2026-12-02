package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithoutHostMTU(t *testing.T) {
	xmlText := `
	<domain><devices>
		<interface type="bridge"><mac address="52:54:00:AA:BB:CC"/><model type="virtio"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:04"/><model type="virtio"/><driver host_mtu="1500"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:05"/><model type="e1000"/><driver host_mtu="  "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:06"/><model type="virtio"/><driver host_mtu=" 9000 "/><mtu size="1500"/></interface>
		<interface type="network"><model type="rtl8139"><driver host_mtu=""/></model></interface>
		<interface type="network"><mac address="52:54:00:00:00:07"/><model type="virtio"/><mtu size="1500"/></interface>
	</devices></domain>`
	got := nicsWithoutHostMTU(xmlText)
	want := []blankHostMTUNIC{
		{MAC: "52:54:00:aa:bb:cc"},
		{MAC: "52:54:00:00:00:05"},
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
	if nicsWithoutHostMTU(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:01"/><driver host_mtu="1500"/></interface></devices></domain>`) != nil {
		t.Fatal("a filled host mtu was marked")
	}
	if nicsWithoutHostMTU(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("a guest without a NIC was marked")
	}
	if nicsWithoutHostMTU(`<domain></domain>`) != nil {
		t.Fatal("missing devices were marked")
	}
	if nicsWithoutHostMTU("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if nicsWithoutHostMTU("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersBlankHostMTU(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"BlankHostMTUNICs": []blankHostMTUNIC{{MAC: "52:54:00:11:22:33"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankhostmtu", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"网卡没有写明主机侧 MTU", "52:54:00:11:22:33", "未写 MAC", "不改网卡", "data-tip", "host_mtu", "默认值", "没有设置 MTU", "队列深度", "接收扩展"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankhostmtu", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "主机侧 MTU 已填写") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
