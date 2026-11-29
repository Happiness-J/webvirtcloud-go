package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNonUTCClock(t *testing.T) {
	local := nonUTCClock(`<domain><clock offset="localtime"><timer name="hypervclock" present="yes"/></clock></domain>`)
	if local == nil || local.Offset != "localtime" {
		t.Fatalf("localtime = %#v", local)
	}
	timezone := nonUTCClock(`<domain><clock offset="timezone" timezone="Asia/Shanghai"/></domain>`)
	if timezone == nil || timezone.Offset != "timezone" {
		t.Fatalf("timezone = %#v", timezone)
	}
	variable := nonUTCClock(`<domain><clock offset="variable" adjustment="3600" basis="utc"/></domain>`)
	if variable == nil || variable.Offset != "variable" {
		t.Fatalf("variable = %#v", variable)
	}
	if nonUTCClock(`<domain><clock offset="utc"><timer name="kvmclock" present="yes"/></clock></domain>`) != nil {
		t.Fatal("utc was marked")
	}
	if nonUTCClock(`<domain><clock offset=" UTC "/></domain>`) != nil {
		t.Fatal("padded utc was marked")
	}
	if nonUTCClock(`<domain><clock><timer name="kvmclock"/></clock></domain>`) != nil {
		t.Fatal("default offset was marked")
	}
	if nonUTCClock(`<domain></domain>`) != nil {
		t.Fatal("definition without a clock was marked")
	}
	if nonUTCClock("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if nonUTCClock("") != nil {
		t.Fatal("empty definition was listed")
	}
}

func TestVMDetailRendersClockOffset(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"ClockOffset": &clockOffsetNotice{Offset: "localtime"},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "clockoffset", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"时钟没有使用 UTC", "localtime", "不改时钟"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "clockoffset", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "时钟偏移已是 UTC") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
