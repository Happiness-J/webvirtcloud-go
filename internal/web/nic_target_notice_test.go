package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithoutTarget(t *testing.T) {
	if nicsWithoutTarget(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an interface was marked")
	}
	missing := nicsWithoutTarget(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:41"></mac><model type="virtio"></model></interface></devices></domain>`)
	if len(missing) != 1 || missing[0].Label != "52:54:00:00:00:41" {
		t.Fatal("interface without a target was not marked")
	}
	blank := nicsWithoutTarget(`<domain><devices><interface type="network"><target dev="  "></target><model type="e1000e"></model></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatal("blank target was not marked")
	}
	kindOnly := nicsWithoutTarget(`<domain><devices><interface type="user"></interface></devices></domain>`)
	if len(kindOnly) != 1 || kindOnly[0].Label != "user" {
		t.Fatal("interface without mac or model was not marked")
	}
	unnamed := nicsWithoutTarget(`<domain><devices><interface></interface></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatal("interface without any label was not marked")
	}
	if nicsWithoutTarget(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:41"></mac><model type="virtio"></model><target dev="vnet0"></target></interface></devices></domain>`) != nil {
		t.Fatal("named target was marked")
	}
	mixed := nicsWithoutTarget(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:41"></mac><target dev="vnet0"></target></interface><interface type="network"><mac address="52:54:00:00:00:42"></mac><model type="virtio"></model></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:42" {
		t.Fatal("one missing target among named targets was not marked")
	}
	if nicsWithoutTarget("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if nicsWithoutTarget("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingNICTarget(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingNICTarget": []missingNICTarget{{Label: "52:54:00:00:00:41"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnictarget", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡目标", "target", "不改网卡", "data-tip", "没有写明网卡连接类型", "52:54:00:00:00:41", "未写标识"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnictarget", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些网卡没有填写 target") {
		t.Fatal("empty data rendered the missing notice")
	}
}
