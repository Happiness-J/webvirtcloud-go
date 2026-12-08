package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestPanicsWithoutAction(t *testing.T) {
	if panicsWithoutAction(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a panic device was marked")
	}
	if !panicsWithoutAction(`<domain><devices><panic model="isa"></panic></devices></domain>`) {
		t.Fatal("panic without an action was not marked")
	}
	if !panicsWithoutAction(`<domain><devices><panic model="pvpanic" action="  "></panic></devices></domain>`) {
		t.Fatal("blank action was not marked")
	}
	if !panicsWithoutAction(`<domain><devices><panic model="hyperv" action="other"></panic></devices></domain>`) {
		t.Fatal("unknown action was not marked")
	}
	for _, action := range []string{"destroy", "restart", "pause", "none"} {
		if panicsWithoutAction(`<domain><devices><panic model="isa" action="` + action + `"></panic></devices></domain>`) {
			t.Fatalf("%s was marked", action)
		}
	}
	if !panicsWithoutAction(`<domain><devices><panic model="isa" action="none"></panic><panic model="pvpanic"></panic></devices></domain>`) {
		t.Fatal("one unset action among known actions was not marked")
	}
	if panicsWithoutAction(`<domain><devices><panic action="destroy"></panic></devices></domain>`) {
		t.Fatal("known action without a model was marked")
	}
	if panicsWithoutAction(`<domain><features><vmcoreinfo state="on"/></features></domain>`) {
		t.Fatal("crash information without a panic device was marked")
	}
	if panicsWithoutAction("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if panicsWithoutAction("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingPanicAction(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingPanicAction": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingpanicaction", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明崩溃通知动作", "action", "destroy", "restart", "pause", "none", "不改设备", "data-tip", "没有写明崩溃通知型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingpanicaction", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有 panic，但没有把 action") {
		t.Fatal("empty data rendered the missing notice")
	}
}
