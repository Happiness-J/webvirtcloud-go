package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidClockTimezone(t *testing.T) {
	if invalidClockTimezone(`<domain><clock offset="timezone" timezone="Asia/Shanghai"/></domain>`) {
		t.Fatal("letters and slash")
	}
	if invalidClockTimezone(`<domain><clock offset="TIMEZONE" timezone=" UTC+8 "/></domain>`) {
		t.Fatal("trimmed mixed case offset")
	}
	if invalidClockTimezone(`<domain><clock offset="timezone" timezone="posix/Etc_GMT-8"/></domain>`) {
		t.Fatal("underscore digit plus hyphen")
	}
	if invalidClockTimezone(`<domain><clock offset="timezone" timezone="zone.1"/></domain>`) {
		t.Fatal("dot")
	}
	if invalidClockTimezone(`<domain><clock offset="utc" timezone=""/></domain>`) {
		t.Fatal("offset is not timezone")
	}
	if invalidClockTimezone(`<domain><clock offset="timezone"/></domain>`) {
		t.Fatal("omitted timezone")
	}
	if invalidClockTimezone(`<domain><clock offset="utc" adjustment=""/></domain>`) {
		t.Fatal("adjustment is not timezone")
	}
	if invalidClockTimezone(`<domain></domain>`) {
		t.Fatal("omitted clock")
	}
	if !invalidClockTimezone(`<domain><clock offset="timezone" timezone=""/></domain>`) {
		t.Fatal("empty timezone")
	}
	if !invalidClockTimezone(`<domain><clock offset="timezone" timezone="  "/></domain>`) {
		t.Fatal("blank timezone")
	}
	if !invalidClockTimezone(`<domain><clock offset="timezone" timezone="Asia Shanghai"/></domain>`) {
		t.Fatal("space")
	}
	if !invalidClockTimezone(`<domain><clock offset="timezone" timezone="Asia/上海"/></domain>`) {
		t.Fatal("non-ascii")
	}
	if !invalidClockTimezone(`<domain><clock offset="timezone" timezone="zone:1"/></domain>`) {
		t.Fatal("colon")
	}
	if !invalidClockTimezone(`<domain><clock offset=" timezone " timezone="bad value"/></domain>`) {
		t.Fatal("trimmed offset still timezone")
	}
	if invalidClockTimezone(`<domain><timer timezone=""/><clock offset="timezone" timezone="UTC"/></domain>`) {
		t.Fatal("timer timezone is not the clock")
	}
	nested := `<domain><clock offset="timezone" timezone="UTC"><timer timezone=""/></clock></domain>`
	if invalidClockTimezone(nested) {
		t.Fatal("nested timer timezone")
	}
	outside := `<clock offset="timezone" timezone=""/><domain><clock offset="timezone" timezone="UTC"/></domain>`
	if invalidClockTimezone(outside) {
		t.Fatal("clock outside domain")
	}
	if invalidClockTimezone("<not") {
		t.Fatal("unreadable")
	}
	if invalidClockTimezone("  ") {
		t.Fatal("blank document")
	}
}

func TestVMDetailRendersInvalidClockTimezone(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidClockTimezone": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidclocktimezone", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明时钟时区", "timezone", "不显示时区", "不改时钟", "data-tip", "没有写明时钟调整"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "Asia/Shanghai") {
		t.Fatal("notice showed a timezone")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidclocktimezone", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 timezone") && strings.Contains(rendered.String(), "但仍没有可用时区") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 timezone，偏移不是 timezone，没有时钟，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
