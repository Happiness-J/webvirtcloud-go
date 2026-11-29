package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestEmulatedNICsSkipsVirtio(t *testing.T) {
	xmlText := `<domain><devices>
		<interface type="network"><mac address="52:54:00:11:22:33"/><model type="virtio"/></interface>
		<interface type="bridge"><mac address="52:54:00:AA:BB:CC"/><model type="e1000e"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:01"/><model type="rtl8139"/></interface>
		<interface type="network"><model type="ne2k_pci"/></interface>
		<interface type="user"><mac address="52:54:00:00:00:02"/></interface>
	</devices></domain>`
	got := emulatedNICs(xmlText)
	if len(got) != 3 || got[0].MAC != "52:54:00:aa:bb:cc" || got[0].Model != "e1000e" || got[1].Model != "rtl8139" || got[2].Model != "ne2k_pci" {
		t.Fatalf("notices = %#v", got)
	}
}

func TestEmulatedNICsRejectsBrokenXML(t *testing.T) {
	if got := emulatedNICs("<domain>"); got != nil {
		t.Fatalf("broken xml = %#v", got)
	}
}

func TestVMDetailRendersEmulatedNICs(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"EmulatedNICs": []nicModelNotice{{MAC: "52:54:00:aa:bb:cc", Model: "e1000e"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "emulatednics", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"模拟网卡", "e1000e", "52:54:00:aa:bb:cc", "不改型号", "virtio"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
}
