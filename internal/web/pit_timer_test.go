package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestOpenPIT(t *testing.T) {
	on := openPIT(`<domain><clock offset="utc"><timer name="pit" tickpolicy="delay"/></clock></domain>`)
	if on == nil || on.Name != "pit" || on.TickPolicy != "delay" {
		t.Fatalf("delay policy = %+v", on)
	}
	missing := openPIT(`<domain><clock offset="utc"><timer name="PIT"/><timer name="kvmclock" present="yes"/></clock></domain>`)
	if missing == nil || missing.Name != "PIT" || missing.TickPolicy != "" {
		t.Fatalf("missing present and policy = %+v", missing)
	}
	blank := openPIT(`<domain><clock><timer name="pit" present=" " tickpolicy=" "/></clock></domain>`)
	if blank == nil || blank.Name != "pit" || blank.TickPolicy != "" {
		t.Fatalf("blank present and policy = %+v", blank)
	}
	present := openPIT(`<domain><clock offset="utc"><timer name="pit" present="yes" tickpolicy="catchup"/></clock></domain>`)
	if present == nil || present.TickPolicy != "catchup" {
		t.Fatalf("present yes = %+v", present)
	}
	if openPIT(`<domain><clock offset="utc"><timer name="pit" present="no"/></clock></domain>`) != nil {
		t.Fatal("explicitly disabled PIT was marked")
	}
	if openPIT(`<domain><clock offset="utc"><timer name="pit" present="NO" tickpolicy="delay"/></clock></domain>`) != nil {
		t.Fatal("uppercase no was marked")
	}
	if openPIT(`<domain><clock offset="utc"><timer name="pit" tickpolicy="discard"/></clock></domain>`) != nil {
		t.Fatal("discard policy was marked")
	}
	if openPIT(`<domain><clock offset="utc"><timer name="pit" present="yes" tickpolicy="DISCARD"/></clock></domain>`) != nil {
		t.Fatal("uppercase discard was marked")
	}
	if openPIT(`<domain><clock offset="utc"><timer name="hpet" present="yes"/></clock></domain>`) != nil {
		t.Fatal("a clock without PIT was marked")
	}
	if openPIT(`<domain><clock offset="utc"/></domain>`) != nil {
		t.Fatal("a clock without timers was marked")
	}
	if openPIT(`<domain></domain>`) != nil {
		t.Fatal("a domain without a clock was marked")
	}
	if openPIT("<not") != nil {
		t.Fatal("invalid XML was marked")
	}
	if openPIT("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersOpenPIT(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"OpenPIT": &pitTimerNotice{Name: "pit", TickPolicy: "delay"},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "openpit", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"旧式 PIT 计时器未关闭", "pit", "delay", "不改计时器", "data-tip", "tickpolicy"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	blankPolicy := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"OpenPIT": &pitTimerNotice{Name: "pit"},
	}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "openpit", blankPolicy); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "没有把 tickpolicy 设为 discard") {
		t.Fatalf("blank policy copy missing: %s", rendered.String())
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "openpit", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "PIT 已关闭") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
