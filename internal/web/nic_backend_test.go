package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVirtioNICsWithoutVhost(t *testing.T) {
	xmlText := `<domain><devices>
		<interface type="network"><mac address="52:54:00:11:22:33"/><model type="virtio"/></interface>
		<interface type="bridge"><mac address="52:54:00:AA:BB:CC"/><model type="virtio"/><driver name="qemu"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:04"/><model type="virtio"/><driver name=" VHOST "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:05"/><model type="virtio"/><driver name=""/></interface>
		<interface type="network"><mac address="52:54:00:00:00:01"/><model type="e1000e"/></interface>
		<interface type="user"><mac address="52:54:00:00:00:02"/><driver name="qemu"/></interface>
	</devices></domain>`
	got := virtioNICsWithoutVhost(xmlText)
	if len(got) != 3 {
		t.Fatalf("notices = %#v", got)
	}
	want := []userBackendNIC{
		{MAC: "52:54:00:11:22:33", Driver: ""},
		{MAC: "52:54:00:aa:bb:cc", Driver: "qemu"},
		{MAC: "52:54:00:00:00:05", Driver: ""},
	}
	for i, item := range want {
		if got[i] != item {
			t.Fatalf("notice %d = %#v, want %#v", i, got[i], item)
		}
	}
	if virtioNICsWithoutVhost("<domain>") != nil || virtioNICsWithoutVhost("  ") != nil {
		t.Fatal("broken or empty xml should not produce notices")
	}
}

func TestVMDetailRendersUserBackendNICs(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"UserBackendNICs": []userBackendNIC{{MAC: "52:54:00:11:22:33"}, {Driver: "qemu"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "userbackendnics", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"网卡仍走模拟后端", "52:54:00:11:22:33", "未写 MAC", "未写明", "qemu", "不改后端"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}

	empty := pageData{Title: "vm", Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "userbackendnics", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已写成 vhost") {
		t.Fatalf("empty state = %s", rendered.String())
	}
}
