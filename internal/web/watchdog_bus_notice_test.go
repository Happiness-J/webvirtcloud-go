package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestWatchdogsWithoutBus(t *testing.T) {
	if watchdogsWithoutBus(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a watchdog was marked")
	}
	if !watchdogsWithoutBus(`<domain><devices><watchdog model="i6300esb" action="reset"></watchdog></devices></domain>`) {
		t.Fatal("watchdog without a bus was not marked")
	}
	if !watchdogsWithoutBus(`<domain><devices><watchdog model="i6300esb" action="reset" bus="  "></watchdog></devices></domain>`) {
		t.Fatal("blank bus was not marked")
	}
	if !watchdogsWithoutBus(`<domain><devices><watchdog model="ib700" action="none" bus="other"></watchdog></devices></domain>`) {
		t.Fatal("unknown bus was not marked")
	}
	for _, bus := range []string{"isa", "pci", "usb"} {
		if watchdogsWithoutBus(`<domain><devices><watchdog model="i6300esb" action="reset" bus="` + bus + `"></watchdog></devices></domain>`) {
			t.Fatalf("%s was marked", bus)
		}
	}
	if !watchdogsWithoutBus(`<domain><devices><watchdog model="i6300esb" action="reset" bus="pci"></watchdog><watchdog model="ib700" action="none"></watchdog></devices></domain>`) {
		t.Fatal("one unset bus among known buses was not marked")
	}
	if watchdogsWithoutBus(`<domain><devices><watchdog bus="pci"></watchdog></devices></domain>`) {
		t.Fatal("known bus without a model was marked")
	}
	if watchdogsWithoutBus("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if watchdogsWithoutBus("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingWatchdogBus(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingWatchdogBus": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingwatchdogbus", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明看门狗总线", "bus", "pci", "usb", "不改看门狗", "data-tip", "没有写明看门狗型号", "看门狗没有写明超时动作"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingwatchdogbus", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有看门狗，但没有把 bus") {
		t.Fatal("empty data rendered the missing notice")
	}
}
