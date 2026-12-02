package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestWatchdogsWithoutAction(t *testing.T) {
	blank := watchdogsWithoutAction(`<domain><devices><watchdog model="i6300esb"/></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "i6300esb" {
		t.Fatalf("missing action = %#v", blank)
	}
	whitespace := watchdogsWithoutAction(`<domain><devices><watchdog model=" ib700 " action="  "/></devices></domain>`)
	if len(whitespace) != 1 || whitespace[0].Model != "ib700" {
		t.Fatalf("blank action = %#v", whitespace)
	}
	unknown := watchdogsWithoutAction(`<domain><devices><watchdog model="diag288" action="inject-nmi"/></devices></domain>`)
	if len(unknown) != 1 || unknown[0].Model != "diag288" {
		t.Fatalf("undocumented action = %#v", unknown)
	}
	mixed := watchdogsWithoutAction(`<domain><devices><watchdog model="i6300esb" action="reset"/><watchdog model="ib700"/></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "ib700" {
		t.Fatalf("mixed = %#v", mixed)
	}
	for _, action := range []string{"reset", "shutdown", "poweroff", "pause", "dump", "none", "RESET"} {
		xmlText := `<domain><devices><watchdog model="i6300esb" action="` + action + `"/></devices></domain>`
		if got := watchdogsWithoutAction(xmlText); got != nil {
			t.Fatalf("action %s was marked: %#v", action, got)
		}
	}
	if watchdogsWithoutAction(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("missing watchdog was marked")
	}
	if watchdogsWithoutAction("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if watchdogsWithoutAction("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersWatchdogWithoutAction(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"BlankWatchdogAction": []blankWatchdogAction{{Model: "i6300esb"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankwatchdogaction", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"看门狗没有写明超时动作", "i6300esb", "默认动作", "不改看门狗", "data-tip", "没有看门狗"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankwatchdogaction", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已写明超时动作") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

// A watchdog action outside the documented set stays marked so the notice matches the written rule.
