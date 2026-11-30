package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVirtioNICsWithoutLinkUp(t *testing.T) {
	xmlText := `<domain><devices>
		<interface type="network"><mac address="52:54:00:11:22:33"/><model type="virtio"/></interface>
		<interface type="bridge"><mac address="52:54:00:AA:BB:CC"/><model type="virtio"/><link state="down"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:04"/><model type="virtio"/><link state=" UP "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:05"/><model type="virtio"/><link state=""/></interface>
		<interface type="network"><mac address="52:54:00:00:00:01"/><model type="e1000e"/></interface>
		<interface type="user"><mac address="52:54:00:00:00:02"/><link state="down"/></interface>
	</devices></domain>`
	got := virtioNICsWithoutLinkUp(xmlText)
	if len(got) != 3 {
		t.Fatalf("notices = %#v", got)
	}
	want := []blankLinkNIC{
		{MAC: "52:54:00:11:22:33", State: ""},
		{MAC: "52:54:00:aa:bb:cc", State: "down"},
		{MAC: "52:54:00:00:00:05", State: ""},
	}
	for i, item := range want {
		if got[i] != item {
			t.Fatalf("notice %d = %#v, want %#v", i, got[i], item)
		}
	}
	if virtioNICsWithoutLinkUp("<domain>") != nil || virtioNICsWithoutLinkUp("  ") != nil {
		t.Fatal("broken or empty xml should not produce notices")
	}
}

func TestVMDetailRendersBlankLinkNICs(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"BlankLinkNICs": []blankLinkNIC{{MAC: "52:54:00:11:22:33"}, {State: "down"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blanklinknics", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"网卡链路没有写明开启", "52:54:00:11:22:33", "未写 MAC", "未写明", "down", "不改链路"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}

	empty := pageData{Title: "vm", Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blanklinknics", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已把链路写成 up") {
		t.Fatalf("empty state = %s", rendered.String())
	}
}
