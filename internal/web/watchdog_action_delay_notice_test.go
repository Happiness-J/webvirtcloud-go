package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestWatchdogsWithoutActionDelay(t *testing.T) {
	if watchdogsWithoutActionDelay(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a watchdog was marked")
	}
	if watchdogsWithoutActionDelay(`<domain><devices><watchdog model="i6300esb" action="reset"></watchdog></devices></domain>`) {
		t.Fatal("omitted delay was marked")
	}
	if watchdogsWithoutActionDelay(`<domain><devices><watchdog model="ib700" actiondelay="0"></watchdog></devices></domain>`) {
		t.Fatal("zero delay was marked")
	}
	if !watchdogsWithoutActionDelay(`<domain><devices><watchdog model="i6300esb" actiondelay="  "></watchdog></devices></domain>`) {
		t.Fatal("blank delay was not marked")
	}
	if !watchdogsWithoutActionDelay(`<domain><devices><watchdog model="diag288" actiondelay=""></watchdog></devices></domain>`) {
		t.Fatal("empty delay was not marked")
	}
	if !watchdogsWithoutActionDelay(`<domain><devices><watchdog model="itco" actiondelay="soon"></watchdog></devices></domain>`) {
		t.Fatal("non-numeric delay was not marked")
	}
	if !watchdogsWithoutActionDelay(`<domain><devices><watchdog model="i6300esb" actiondelay="-1"></watchdog></devices></domain>`) {
		t.Fatal("negative delay was not marked")
	}
	if watchdogsWithoutActionDelay(`<domain><devices><watchdog model="i6300esb" actiondelay="250"></watchdog><watchdog model="ib700" actiondelay="0"></watchdog></devices></domain>`) {
		t.Fatal("numeric delays were marked")
	}
	if !watchdogsWithoutActionDelay(`<domain><devices><watchdog model="i6300esb" action="reset" actiondelay="250"></watchdog><watchdog model="ib700" actiondelay=" "></watchdog></devices></domain>`) {
		t.Fatal("one blank delay among numeric delays was not marked")
	}
	if watchdogsWithoutActionDelay(`<domain><devices><watchdog actiondelay="10"></watchdog></devices></domain>`) {
		t.Fatal("numeric delay without a model was marked")
	}
	if watchdogsWithoutActionDelay(`<domain><devices><rng model="virtio"></rng></devices></domain>`) {
		t.Fatal("another device was marked as a watchdog")
	}
	if watchdogsWithoutActionDelay("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if watchdogsWithoutActionDelay("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingWatchdogActionDelay(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingWatchdogActionDelay": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingwatchdogactiondelay", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明看门狗动作延迟", "actiondelay", "不改看门狗", "data-tip", "看门狗没有写明超时动作", "省略"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingwatchdogactiondelay", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有看门狗，但 actiondelay") {
		t.Fatal("empty data rendered the missing notice")
	}
}
