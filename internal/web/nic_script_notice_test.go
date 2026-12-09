package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithoutScript(t *testing.T) {
	if nicsWithoutScript(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an interface was marked")
	}
	missing := nicsWithoutScript(`<domain><devices><interface type="ethernet"><mac address="52:54:00:00:00:31"></mac><model type="virtio"></model></interface></devices></domain>`)
	if len(missing) != 1 || missing[0].Label != "52:54:00:00:00:31" {
		t.Fatal("ethernet interface without a script was not marked")
	}
	blank := nicsWithoutScript(`<domain><devices><interface type="Ethernet"><script path="  "></script><model type="e1000e"></model></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatal("blank script was not marked")
	}
	unnamed := nicsWithoutScript(`<domain><devices><interface type="ethernet"></interface></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatal("ethernet interface without a label was not marked")
	}
	if nicsWithoutScript(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:31"></mac></interface></devices></domain>`) != nil {
		t.Fatal("non-ethernet interface was marked")
	}
	if nicsWithoutScript(`<domain><devices><interface type="ethernet"><mac address="52:54:00:00:00:31"></mac><script path="/etc/qemu-ifup"></script></interface></devices></domain>`) != nil {
		t.Fatal("named script was marked")
	}
	mixed := nicsWithoutScript(`<domain><devices><interface type="ethernet"><mac address="52:54:00:00:00:31"></mac><script path="/etc/qemu-ifup"></script></interface><interface type="ethernet"><mac address="52:54:00:00:00:32"></mac><model type="virtio"></model></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:32" {
		t.Fatal("one missing script among named scripts was not marked")
	}
	if nicsWithoutScript("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if nicsWithoutScript("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingNICScript(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingNICScript": []missingNICScript{{Label: "52:54:00:00:00:31"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnicscript", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡脚本", "script", "不改网卡", "data-tip", "没有写明网卡连接类型", "52:54:00:00:00:31", "未写标识", "其它连接类型不参与"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnicscript", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些以太网网卡没有填写 script") {
		t.Fatal("empty data rendered the missing notice")
	}
}
