package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithoutAlias(t *testing.T) {
	if nicsWithoutAlias(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an interface was marked")
	}
	missing := nicsWithoutAlias(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:11"></mac><model type="virtio"></model></interface></devices></domain>`)
	if len(missing) != 1 || missing[0].Label != "52:54:00:00:00:11" {
		t.Fatal("interface without an alias was not marked")
	}
	blank := nicsWithoutAlias(`<domain><devices><interface type="network"><alias name="  "></alias><model type="e1000e"></model></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatal("blank alias was not marked")
	}
	kindOnly := nicsWithoutAlias(`<domain><devices><interface type="user"></interface></devices></domain>`)
	if len(kindOnly) != 1 || kindOnly[0].Label != "user" {
		t.Fatal("interface without mac or model was not marked")
	}
	unnamed := nicsWithoutAlias(`<domain><devices><interface></interface></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatal("interface without any label was not marked")
	}
	if nicsWithoutAlias(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:11"></mac><model type="virtio"></model><alias name="ua-net0"></alias></interface></devices></domain>`) != nil {
		t.Fatal("named alias was marked")
	}
	mixed := nicsWithoutAlias(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:11"></mac><alias name="ua-net0"></alias></interface><interface type="network"><mac address="52:54:00:00:00:12"></mac><model type="virtio"></model></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:12" {
		t.Fatal("one missing alias among named aliases was not marked")
	}
	if nicsWithoutAlias("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if nicsWithoutAlias("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingNICAlias(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingNICAlias": []missingNICAlias{{Label: "52:54:00:00:00:11"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnicalias", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡别名", "alias", "不改网卡", "data-tip", "没有写明网卡型号", "52:54:00:00:00:11", "未写标识"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnicalias", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些网卡没有填写 alias") {
		t.Fatal("empty data rendered the missing notice")
	}
}
