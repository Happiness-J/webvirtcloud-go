package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithoutLinkState(t *testing.T) {
	if nicsWithoutLinkState(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an interface was marked")
	}
	if nicsWithoutLinkState(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:81"></mac><model type="virtio"></model></interface></devices></domain>`) != nil {
		t.Fatal("interface without a link element was marked")
	}
	missing := nicsWithoutLinkState(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:81"></mac><model type="virtio"></model><link></link></interface></devices></domain>`)
	if len(missing) != 1 || missing[0].Label != "52:54:00:00:00:81" {
		t.Fatal("interface with an empty link state was not marked")
	}
	blank := nicsWithoutLinkState(`<domain><devices><interface type="network"><model type="e1000e"></model><link state="  "></link></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatal("blank link state was not marked")
	}
	other := nicsWithoutLinkState(`<domain><devices><interface type="user"><link state="other"></link></interface></devices></domain>`)
	if len(other) != 1 || other[0].Label != "user" {
		t.Fatal("unknown link state was not marked")
	}
	unnamed := nicsWithoutLinkState(`<domain><devices><interface><link state=""></link></interface></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatal("interface without any label was not marked")
	}
	for _, state := range []string{"up", "down", " UP ", "Down"} {
		if nicsWithoutLinkState(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:81"></mac><link state="`+state+`"></link></interface></devices></domain>`) != nil {
			t.Fatalf("%s was marked", state)
		}
	}
	mixed := nicsWithoutLinkState(`<domain><devices><interface type="bridge"><mac address="52:54:00:00:00:81"></mac><link state="up"></link></interface><interface type="network"><mac address="52:54:00:00:00:82"></mac><model type="virtio"></model><link state="other"></link></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "52:54:00:00:00:82" {
		t.Fatal("one unknown state among known states was not marked")
	}
	if nicsWithoutLinkState("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if nicsWithoutLinkState("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingNICLinkState(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingNICLinkState": []missingNICLinkState{{Label: "52:54:00:00:00:81"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingniclinkstate", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡链路", "state", "不改网卡", "data-tip", "没有写明网卡链路状态", "52:54:00:00:00:81", "未写标识"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingniclinkstate", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些网卡填写了 link，但 state") {
		t.Fatal("empty data rendered the missing notice")
	}
}
