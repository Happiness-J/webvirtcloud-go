package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithoutROMDisabled(t *testing.T) {
	xmlText := `
	<domain><devices>
		<interface type="bridge"><mac address="52:54:00:AA:BB:CC"/><model type="virtio"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:04"/><model type="virtio"/><rom enabled="no" file="/usr/share/qemu/pxe-virtio.rom"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:05"/><model type="e1000"/><rom enabled=" NO "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:06"/><model type="virtio"/><rom enabled=" "/></interface>
		<interface type="network"><model type="rtl8139"><rom enabled="no"/></model></interface>
		<interface type="network"><mac address="52:54:00:00:00:07"/><model type="virtio"/><rom file="/usr/share/qemu/pxe-virtio.rom"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:08"/><model type="virtio"/><rom enabled="yes"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:09"/><model type="e1000e"/><driver txmode="iothread"/></interface>
	</devices></domain>`
	got := nicsWithoutROMDisabled(xmlText)
	want := []enabledBootROMNIC{
		{MAC: "52:54:00:aa:bb:cc", Enabled: ""},
		{MAC: "52:54:00:00:00:06", Enabled: ""},
		{MAC: "", Enabled: ""},
		{MAC: "52:54:00:00:00:07", Enabled: ""},
		{MAC: "52:54:00:00:00:08", Enabled: "yes"},
		{MAC: "52:54:00:00:00:09", Enabled: ""},
	}
	if len(got) != len(want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("item %d = %#v, want %#v", i, got[i], want[i])
		}
	}
	if nicsWithoutROMDisabled(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:01"/><rom enabled="no"/></interface></devices></domain>`) != nil {
		t.Fatal("a disabled boot ROM was marked")
	}
	if nicsWithoutROMDisabled(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("a guest without a NIC was marked")
	}
	if nicsWithoutROMDisabled(`<domain></domain>`) != nil {
		t.Fatal("missing devices were marked")
	}
	if nicsWithoutROMDisabled("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if nicsWithoutROMDisabled("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersEnabledBootROM(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"EnabledBootROMNICs": []enabledBootROMNIC{{MAC: "52:54:00:11:22:33", Enabled: "yes"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "enabledbootrom", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"网卡没有关闭启动只读存储器", "52:54:00:11:22:33", "yes", "未写 MAC", "未写明", "不改网卡", "data-tip", "rom enabled", "模拟后端", "发送模式"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "enabledbootrom", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已把 rom enabled 写成 no") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
