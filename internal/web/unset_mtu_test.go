package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestUnsetMTUNICs(t *testing.T) {
	xmlText := `<domain><devices>
		<interface type="network"><mac address="52:54:00:11:22:33"/><model type="virtio"/></interface>
		<interface type="bridge"><mac address="52:54:00:AA:BB:CC"/><mtu size=""/><model type="virtio"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:04"/><mtu size="1500"/></interface>
		<interface type="network"><model type="e1000e"/></interface>
	</devices></domain>`
	got := unsetMTUNICs(xmlText)
	if len(got) != 3 || got[0].MAC != "52:54:00:11:22:33" || got[1].MAC != "52:54:00:aa:bb:cc" || got[2].MAC != "" {
		t.Fatalf("notices = %#v", got)
	}
}

func TestUnsetMTUNICsRejectsBrokenXML(t *testing.T) {
	if got := unsetMTUNICs("<domain>"); got != nil {
		t.Fatalf("broken xml = %#v", got)
	}
	if got := unsetMTUNICs("  "); got != nil {
		t.Fatalf("blank xml = %#v", got)
	}
}

func TestVMDetailRendersUnsetMTUNICs(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"UnsetMTUNICs": []unsetMTUNIC{{MAC: "52:54:00:11:22:33"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "unsetmtu", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有设置 MTU", "52:54:00:11:22:33", "未写 MAC", "不改 MTU", "大包会被丢掉"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
}
