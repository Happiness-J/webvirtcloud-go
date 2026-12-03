package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestWatchdogsWithoutModel(t *testing.T) {
	if watchdogsWithoutModel(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a watchdog was marked")
	}
	if !watchdogsWithoutModel(`<domain><devices><watchdog action="reset"></watchdog></devices></domain>`) {
		t.Fatal("watchdog without a model was not marked")
	}
	if !watchdogsWithoutModel(`<domain><devices><watchdog model="other" action="reset"></watchdog></devices></domain>`) {
		t.Fatal("unknown model was not marked")
	}
	for _, model := range []string{"i6300esb", "ib700", "diag288", "itco"} {
		if watchdogsWithoutModel(`<domain><devices><watchdog model="` + model + `" action="reset"></watchdog></devices></domain>`) {
			t.Fatalf("%s was marked", model)
		}
	}
	if watchdogsWithoutModel("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if watchdogsWithoutModel("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingWatchdogModel(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingWatchdogModel": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingwatchdogmodel", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明看门狗型号", "model", "i6300esb", "不改看门狗", "data-tip", "看门狗没有写明超时动作"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingwatchdogmodel", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有看门狗") {
		t.Fatal("empty data rendered the missing notice")
	}
}
