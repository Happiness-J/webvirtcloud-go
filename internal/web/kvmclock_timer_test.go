package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingKVMClock(t *testing.T) {
	absent := missingKVMClock(`<domain><clock offset="utc"><timer name="rtc" tickpolicy="catchup"/></clock></domain>`)
	if absent == nil || absent.Name != "" {
		t.Fatalf("clock without kvmclock = %+v", absent)
	}
	disabled := missingKVMClock(`<domain><clock offset="utc"><timer name="kvmclock" present="no"/></clock></domain>`)
	if disabled == nil || disabled.Name != "kvmclock" {
		t.Fatalf("disabled kvmclock = %+v", disabled)
	}
	upperNo := missingKVMClock(`<domain><clock offset="utc"><timer name="KVMClock" present="NO"/></clock></domain>`)
	if upperNo == nil || upperNo.Name != "KVMClock" {
		t.Fatalf("uppercase disabled = %+v", upperNo)
	}
	blankPresent := missingKVMClock(`<domain><clock offset="utc"><timer name="kvmclock" present=" "/></clock></domain>`)
	if blankPresent != nil {
		t.Fatalf("blank present was marked: %+v", blankPresent)
	}
	on := missingKVMClock(`<domain><clock offset="utc"><timer name="kvmclock" present="yes"/></clock></domain>`)
	if on != nil {
		t.Fatalf("present yes was marked: %+v", on)
	}
	implied := missingKVMClock(`<domain><clock offset="utc"><timer name="kvmclock"/></clock></domain>`)
	if implied != nil {
		t.Fatalf("implied present was marked: %+v", implied)
	}
	other := missingKVMClock(`<domain><clock offset="utc"><timer name="pit" present="no"/><timer name="kvmclock" present="yes"/></clock></domain>`)
	if other != nil {
		t.Fatalf("other disabled timer was marked: %+v", other)
	}
	if missingKVMClock(`<domain><clock offset="utc"/></domain>`) == nil {
		t.Fatal("a clock without timers was not marked")
	}
	if missingKVMClock(`<domain></domain>`) != nil {
		t.Fatal("a domain without a clock was marked")
	}
	if missingKVMClock("<not") != nil {
		t.Fatal("invalid XML was marked")
	}
	if missingKVMClock("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingKVMClock(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingKVMClock": &kvmClockNotice{Name: "kvmclock"},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingkvmclock", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有 kvmclock", "kvmclock", "没有开启", "不改计时器", "data-tip", "模拟时钟"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	unnamed := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingKVMClock": &kvmClockNotice{},
	}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingkvmclock", unnamed); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "定义里没有 kvmclock") {
		t.Fatalf("unnamed copy missing: %s", rendered.String())
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingkvmclock", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "kvmclock 已开启") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
