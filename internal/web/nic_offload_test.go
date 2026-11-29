package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVirtioNICsWithOpenOffload(t *testing.T) {
	xmlText := `<domain><devices>
		<interface type="network"><mac address="52:54:00:11:22:33"/><model type="virtio"/></interface>
		<interface type="bridge"><mac address="52:54:00:AA:BB:CC"/><model type="virtio"/><driver name="vhost"><host csum="off" gso="off" tso4="off" tso6="off" ecn="off" ufo="off"/><guest csum="off" tso4="off" tso6="off" ecn="off" ufo="off"/></driver></interface>
		<interface type="network"><mac address="52:54:00:00:00:04"/><model type="virtio"/><driver><host state="off"/></driver></interface>
		<interface type="network"><mac address="52:54:00:00:00:05"/><model type="virtio"/><driver><guest state="OFF"/></driver></interface>
		<interface type="network"><mac address="52:54:00:00:00:06"/><model type="virtio"/><driver><host state="on"/><guest state="off"/></driver></interface>
		<interface type="network"><mac address="52:54:00:00:00:07"/><model type="virtio"/><driver><host state="off"/><guest state="off"/></driver></interface>
		<interface type="network"><mac address="52:54:00:00:00:01"/><model type="e1000e"/></interface>
		<interface type="user"><mac address="52:54:00:00:00:02"/></interface>
	</devices></domain>`
	got := virtioNICsWithOpenOffload(xmlText)
	if len(got) != 5 {
		t.Fatalf("notices = %#v", got)
	}
	want := []openOffloadNIC{
		{MAC: "52:54:00:11:22:33", Sides: []string{"host", "guest"}},
		{MAC: "52:54:00:aa:bb:cc", Sides: []string{"host", "guest"}},
		{MAC: "52:54:00:00:00:04", Sides: []string{"guest"}},
		{MAC: "52:54:00:00:00:05", Sides: []string{"host"}},
		{MAC: "52:54:00:00:00:06", Sides: []string{"host"}},
	}
	for i, item := range want {
		if got[i].MAC != item.MAC || strings.Join(got[i].Sides, ",") != strings.Join(item.Sides, ",") {
			t.Fatalf("notice %d = %#v, want %#v", i, got[i], item)
		}
	}
}

func TestVirtioNICsWithOpenOffloadRejectsBrokenXML(t *testing.T) {
	if got := virtioNICsWithOpenOffload("<domain>"); got != nil {
		t.Fatalf("broken xml = %#v", got)
	}
}

func TestVMDetailRendersOpenOffloadNICs(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"OpenOffloadNICs": []openOffloadNIC{{MAC: "52:54:00:11:22:33", Sides: []string{"host", "guest"}}, {Sides: []string{"guest"}}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "openoffloadnics", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有关闭卸载", "52:54:00:11:22:33", "host、guest", "未写 MAC", "不改卸载", "guest"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
}
