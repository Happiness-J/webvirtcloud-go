package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVirtioNICsWithoutEventIdxOff(t *testing.T) {
	xmlText := `<domain><devices>
		<interface type="network"><mac address="52:54:00:11:22:33"/><model type="virtio"/></interface>
		<interface type="bridge"><mac address="52:54:00:AA:BB:CC"/><model type="virtio"/><driver name="vhost" event_idx="off"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:04"/><model type="virtio"/><driver event_idx="on"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:05"/><model type="virtio"/><driver event_idx=" OFF "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:06"/><model type="virtio"/><driver event_idx=" "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:07"/><model type="virtio"/><driver name="vhost"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:08"/><model type="virtio"/><driver event_idx="maybe"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:01"/><model type="e1000e"/><driver event_idx="on"/></interface>
		<interface type="user"><mac address="52:54:00:00:00:02"/></interface>
	</devices></domain>`
	got := virtioNICsWithoutEventIdxOff(xmlText)
	if len(got) != 5 {
		t.Fatalf("notices = %#v", got)
	}
	want := []openEventIdxNIC{
		{MAC: "52:54:00:11:22:33", EventIdx: ""},
		{MAC: "52:54:00:00:00:04", EventIdx: "on"},
		{MAC: "52:54:00:00:00:06", EventIdx: ""},
		{MAC: "52:54:00:00:00:07", EventIdx: ""},
		{MAC: "52:54:00:00:00:08", EventIdx: "maybe"},
	}
	for i, item := range want {
		if got[i].MAC != item.MAC || got[i].EventIdx != item.EventIdx {
			t.Fatalf("notice %d = %#v, want %#v", i, got[i], item)
		}
	}
	if virtioNICsWithoutEventIdxOff("  ") != nil {
		t.Fatal("blank xml")
	}
	if virtioNICsWithoutEventIdxOff("<domain>") != nil {
		t.Fatal("broken xml")
	}
}

func TestVMDetailRendersOpenEventIdxNICs(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"OpenEventIdxNICs": []openEventIdxNIC{{MAC: "52:54:00:11:22:33", EventIdx: "on"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "openeventidxnics", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有关闭事件索引", "52:54:00:11:22:33", "on", "未写 MAC", "未写明", "不改驱动", "event_idx", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	var empty strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&empty, "openeventidxnics", pageData{Data: map[string]any{}}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(empty.String(), "都已把 event_idx 写成 off") {
		t.Fatalf("empty = %s", empty.String())
	}
}
