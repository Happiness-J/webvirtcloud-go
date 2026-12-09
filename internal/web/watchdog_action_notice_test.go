package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestWatchdogsWithoutKnownAction(t *testing.T) {
	if watchdogsWithoutKnownAction(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a watchdog was marked")
	}
	if watchdogsWithoutKnownAction(`<domain><devices><watchdog model="i6300esb"></watchdog></devices></domain>`) {
		t.Fatal("omitted action was marked")
	}
	if !watchdogsWithoutKnownAction(`<domain><devices><watchdog model="i6300esb" action=""></watchdog></devices></domain>`) {
		t.Fatal("blank action was not marked")
	}
	if !watchdogsWithoutKnownAction(`<domain><devices><watchdog model="ib700" action="  "></watchdog></devices></domain>`) {
		t.Fatal("padded blank action was not marked")
	}
	if !watchdogsWithoutKnownAction(`<domain><devices><watchdog model="i6300esb" action="reboot"></watchdog></devices></domain>`) {
		t.Fatal("unknown action was not marked")
	}
	for _, value := range []string{"reset", "shutdown", "poweroff", "pause", "dump", "none", "inject-nmi", " Reset "} {
		if watchdogsWithoutKnownAction(`<domain><devices><watchdog model="i6300esb" action="` + value + `"></watchdog></devices></domain>`) {
			t.Fatalf("known action %q was marked", value)
		}
	}
	if !watchdogsWithoutKnownAction(`<domain><devices><watchdog model="i6300esb" action="reset"></watchdog><watchdog model="ib700" action="other"></watchdog></devices></domain>`) {
		t.Fatal("a second watchdog with an invalid action was not marked")
	}
	if watchdogsWithoutKnownAction("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if watchdogsWithoutKnownAction("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingWatchdogAction(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingWatchdogAction": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingwatchdogaction", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明看门狗动作", "action", "inject-nmi", "不改看门狗", "data-tip", "看门狗没有写明超时动作"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingwatchdogaction", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "动作已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
