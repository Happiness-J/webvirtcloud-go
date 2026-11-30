package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestOpenRTC(t *testing.T) {
	delay := openRTC(`<domain><clock offset="utc"><timer name="rtc" tickpolicy="delay"/></clock></domain>`)
	if delay == nil || delay.Name != "rtc" || delay.TickPolicy != "delay" {
		t.Fatalf("delay policy = %+v", delay)
	}
	missing := openRTC(`<domain><clock offset="utc"><timer name="RTC"/><timer name="kvmclock" present="yes"/></clock></domain>`)
	if missing == nil || missing.Name != "RTC" || missing.TickPolicy != "" {
		t.Fatalf("missing present and policy = %+v", missing)
	}
	blank := openRTC(`<domain><clock><timer name="rtc" present=" " tickpolicy=" "/></clock></domain>`)
	if blank == nil || blank.Name != "rtc" || blank.TickPolicy != "" {
		t.Fatalf("blank present and policy = %+v", blank)
	}
	present := openRTC(`<domain><clock offset="utc"><timer name="rtc" present="yes" tickpolicy="merge"/></clock></domain>`)
	if present == nil || present.TickPolicy != "merge" {
		t.Fatalf("present yes = %+v", present)
	}
	if openRTC(`<domain><clock offset="utc"><timer name="rtc" present="no"/></clock></domain>`) != nil {
		t.Fatal("explicitly disabled RTC was marked")
	}
	if openRTC(`<domain><clock offset="utc"><timer name="rtc" present="NO" tickpolicy="delay"/></clock></domain>`) != nil {
		t.Fatal("uppercase no was marked")
	}
	if openRTC(`<domain><clock offset="utc"><timer name="rtc" tickpolicy="catchup"/></clock></domain>`) != nil {
		t.Fatal("catchup policy was marked")
	}
	if openRTC(`<domain><clock offset="utc"><timer name="rtc" present="yes" tickpolicy="CATCHUP"/></clock></domain>`) != nil {
		t.Fatal("uppercase catchup was marked")
	}
	if openRTC(`<domain><clock offset="utc"><timer name="pit" present="yes" tickpolicy="delay"/></clock></domain>`) != nil {
		t.Fatal("a clock without RTC was marked")
	}
	if openRTC(`<domain><clock offset="utc"/></domain>`) != nil {
		t.Fatal("a clock without timers was marked")
	}
	if openRTC(`<domain></domain>`) != nil {
		t.Fatal("a domain without a clock was marked")
	}
	if openRTC("<not") != nil {
		t.Fatal("invalid XML was marked")
	}
	if openRTC("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersOpenRTC(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"OpenRTC": &rtcTimerNotice{Name: "rtc", TickPolicy: "delay"},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "openrtc", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"实时时钟不是追平策略", "rtc", "delay", "不改计时器", "data-tip", "tickpolicy"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	blankPolicy := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"OpenRTC": &rtcTimerNotice{Name: "rtc"},
	}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "openrtc", blankPolicy); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "没有把 tickpolicy 设为 catchup") {
		t.Fatalf("blank policy copy missing: %s", rendered.String())
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "openrtc", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "tickpolicy 已是 catchup") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
