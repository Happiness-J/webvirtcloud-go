package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithoutFilter(t *testing.T) {
	if nicsWithoutFilter(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an interface was marked")
	}
	missing := nicsWithoutFilter(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:21"></mac><model type="virtio"></model></interface></devices></domain>`)
	if len(missing) != 1 || missing[0].Label != "52:54:00:00:00:21" {
		t.Fatal("interface without a filter was not marked")
	}
	blank := nicsWithoutFilter(`<domain><devices><interface type="network"><filterref filter="  "></filterref><model type="e1000e"></model></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatal("blank filter was not marked")
	}
	kindOnly := nicsWithoutFilter(`<domain><devices><interface type="user"></interface></devices></domain>`)
	if len(kindOnly) != 1 || kindOnly[0].Label != "user" {
		t.Fatal("interface without mac or model was not marked")
	}
	unnamed := nicsWithoutFilter(`<domain><devices><interface></interface></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatal("interface without any label was not marked")
	}
	if nicsWithoutFilter(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:21"></mac><model type="virtio"></model><filterref filter="clean-traffic"></filterref></interface></devices></domain>`) != nil {
		t.Fatal("named filter was marked")
	}
	mixed := nicsWithoutFilter(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:21"></mac><filterref filter="clean-traffic"></filterref></interface><interface type="network"><mac address="52:54:00:00:00:22"></mac><model type="virtio"></model></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:22" {
		t.Fatal("one missing filter among named filters was not marked")
	}
	if nicsWithoutFilter("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if nicsWithoutFilter("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingNICFilter(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingNICFilter": []missingNICFilter{{Label: "52:54:00:00:00:21"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnicfilter", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡过滤", "filterref", "不改网卡", "data-tip", "没有写明网卡型号", "52:54:00:00:00:21", "未写标识"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnicfilter", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些网卡没有填写 filterref") {
		t.Fatal("empty data rendered the missing notice")
	}
}
