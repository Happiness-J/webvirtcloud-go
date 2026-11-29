package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestOpenHPET(t *testing.T) {
	on := openHPET(`<domain><clock offset="utc"><timer name="hpet" present="yes"/></clock></domain>`)
	if on == nil || on.Name != "hpet" {
		t.Fatalf("present yes = %+v", on)
	}
	mixed := openHPET(`<domain><clock offset="utc"><timer name="HPET"/><timer name="kvmclock" present="yes"/></clock></domain>`)
	if mixed == nil || mixed.Name != "HPET" {
		t.Fatalf("missing present = %+v", mixed)
	}
	blank := openHPET(`<domain><clock><timer name="hpet" present=" "/></clock></domain>`)
	if blank == nil || blank.Name != "hpet" {
		t.Fatalf("blank present = %+v", blank)
	}
	if openHPET(`<domain><clock offset="utc"><timer name="hpet" present="no"/></clock></domain>`) != nil {
		t.Fatal("explicitly disabled HPET was marked")
	}
	if openHPET(`<domain><clock offset="utc"><timer name="hpet" present="NO"/></clock></domain>`) != nil {
		t.Fatal("uppercase no was marked")
	}
	if openHPET(`<domain><clock offset="utc"><timer name="kvmclock" present="yes"/></clock></domain>`) != nil {
		t.Fatal("a clock without HPET was marked")
	}
	if openHPET(`<domain><clock offset="utc"/></domain>`) != nil {
		t.Fatal("a clock without timers was marked")
	}
	if openHPET(`<domain></domain>`) != nil {
		t.Fatal("a domain without a clock was marked")
	}
	if openHPET("<not") != nil {
		t.Fatal("invalid XML was marked")
	}
	if openHPET("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersOpenHPET(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"OpenHPET": &hpetTimerNotice{Name: "hpet"},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "openhpet", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"高精度计时器仍开着", "hpet", "不改计时器", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "openhpet", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "HPET 已关闭") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
