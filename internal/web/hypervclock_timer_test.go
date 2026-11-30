package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingHypervClock(t *testing.T) {
	absent := missingHypervClock(`<domain><clock offset="localtime"><timer name="rtc" tickpolicy="catchup"/></clock></domain>`)
	if absent == nil || absent.Name != "" || absent.Present != "" {
		t.Fatalf("clock without hypervclock = %+v", absent)
	}
	disabled := missingHypervClock(`<domain><clock offset="localtime"><timer name="hypervclock" present="no"/></clock></domain>`)
	if disabled == nil || disabled.Name != "hypervclock" || disabled.Present != "no" {
		t.Fatalf("disabled hypervclock = %+v", disabled)
	}
	upperNo := missingHypervClock(`<domain><clock offset="localtime"><timer name="HypervClock" present="NO"/></clock></domain>`)
	if upperNo == nil || upperNo.Name != "HypervClock" || upperNo.Present != "NO" {
		t.Fatalf("uppercase disabled = %+v", upperNo)
	}
	blankPresent := missingHypervClock(`<domain><clock offset="localtime"><timer name="hypervclock" present=" "/></clock></domain>`)
	if blankPresent == nil || blankPresent.Name != "hypervclock" || blankPresent.Present != "" {
		t.Fatalf("blank present = %+v", blankPresent)
	}
	implied := missingHypervClock(`<domain><clock offset="localtime"><timer name="hypervclock"/></clock></domain>`)
	if implied == nil || implied.Name != "hypervclock" || implied.Present != "" {
		t.Fatalf("implied present = %+v", implied)
	}
	otherPresent := missingHypervClock(`<domain><clock offset="localtime"><timer name="hypervclock" present="maybe"/></clock></domain>`)
	if otherPresent == nil || otherPresent.Present != "maybe" {
		t.Fatalf("non-yes present = %+v", otherPresent)
	}
	on := missingHypervClock(`<domain><clock offset="localtime"><timer name="hypervclock" present="yes"/></clock></domain>`)
	if on != nil {
		t.Fatalf("present yes was marked: %+v", on)
	}
	upperYes := missingHypervClock(`<domain><clock offset="localtime"><timer name="hypervclock" present="YES"/></clock></domain>`)
	if upperYes != nil {
		t.Fatalf("uppercase yes was marked: %+v", upperYes)
	}
	other := missingHypervClock(`<domain><clock offset="localtime"><timer name="kvmclock" present="no"/><timer name="hypervclock" present="yes"/></clock></domain>`)
	if other != nil {
		t.Fatalf("other disabled timer was marked: %+v", other)
	}
	if missingHypervClock(`<domain><clock offset="localtime"/></domain>`) == nil {
		t.Fatal("a clock without timers was not marked")
	}
	if missingHypervClock(`<domain></domain>`) != nil {
		t.Fatal("a domain without a clock was marked")
	}
	if missingHypervClock("<not") != nil {
		t.Fatal("invalid XML was marked")
	}
	if missingHypervClock("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingHypervClock(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHypervClock": &hypervClockNotice{Name: "hypervclock", Present: "no"},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervclock", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有 Hyper-V 时钟", "hypervclock", "present", "no", "不是 yes", "不改计时器", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	unnamed := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHypervClock": &hypervClockNotice{},
	}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervclock", unnamed); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "定义里没有 hypervclock") {
		t.Fatalf("unnamed copy missing: %s", rendered.String())
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervclock", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "hypervclock 已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
