package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVirtioNICsWithoutIOEventFDOff(t *testing.T) {
	xmlText := `<domain><devices>
		<interface type="network"><mac address="52:54:00:11:22:33"/><model type="virtio"/></interface>
		<interface type="bridge"><mac address="52:54:00:AA:BB:CC"/><model type="virtio"/><driver name="vhost" ioeventfd="off" event_idx="on"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:04"/><model type="virtio"/><driver ioeventfd="on"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:05"/><model type="virtio"/><driver ioeventfd=" OFF "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:06"/><model type="virtio"/><driver ioeventfd=" "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:07"/><model type="virtio"/><driver name="vhost" event_idx="off"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:08"/><model type="virtio"/><driver ioeventfd="maybe"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:01"/><model type="e1000e"/><driver ioeventfd="on"/></interface>
		<interface type="user"><mac address="52:54:00:00:00:02"/></interface>
	</devices></domain>`
	got := virtioNICsWithoutIOEventFDOff(xmlText)
	if len(got) != 5 {
		t.Fatalf("notices = %#v", got)
	}
	want := []openIOEventFDNIC{
		{MAC: "52:54:00:11:22:33", IOEventFD: ""},
		{MAC: "52:54:00:00:00:04", IOEventFD: "on"},
		{MAC: "52:54:00:00:00:06", IOEventFD: ""},
		{MAC: "52:54:00:00:00:07", IOEventFD: ""},
		{MAC: "52:54:00:00:00:08", IOEventFD: "maybe"},
	}
	for i, item := range want {
		if got[i].MAC != item.MAC || got[i].IOEventFD != item.IOEventFD {
			t.Fatalf("notice %d = %#v, want %#v", i, got[i], item)
		}
	}
	if virtioNICsWithoutIOEventFDOff(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:01"/><model type="virtio"/><driver ioeventfd="off"/></interface></devices></domain>`) != nil {
		t.Fatal("closed descriptor marked")
	}
	if virtioNICsWithoutIOEventFDOff(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("no nic")
	}
	if virtioNICsWithoutIOEventFDOff("  ") != nil {
		t.Fatal("blank xml")
	}
	if virtioNICsWithoutIOEventFDOff("<domain>") != nil {
		t.Fatal("broken xml")
	}
}

func TestVMDetailRendersOpenIOEventFDNICs(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"OpenIOEventFDNICs": []openIOEventFDNIC{{MAC: "52:54:00:11:22:33", IOEventFD: "on"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "openioeventfdnics", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"网卡没有关闭事件文件描述符", "52:54:00:11:22:33", "on", "未写 MAC", "未写明", "不改网卡", "ioeventfd", "event_idx", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	var empty strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&empty, "openioeventfdnics", pageData{Data: map[string]any{}}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(empty.String(), "都已把 ioeventfd 写成 off") {
		t.Fatalf("empty = %s", empty.String())
	}
}
