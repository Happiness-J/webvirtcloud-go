package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidClockStart(t *testing.T) {
	if invalidClockStart(`<domain><clock offset="absolute" start="0"/></domain>`) {
		t.Fatal("zero")
	}
	if invalidClockStart(`<domain><clock offset="ABSOLUTE" start=" 123 "/></domain>`) {
		t.Fatal("trimmed mixed case")
	}
	if invalidClockStart(`<domain><clock offset="absolute" start="9223372036854775808"/></domain>`) {
		t.Fatal("uint64 range")
	}
	if invalidClockStart(`<domain><clock offset="variable" start=""/></domain>`) {
		t.Fatal("offset is not absolute")
	}
	if invalidClockStart(`<domain><clock offset="absolute"/></domain>`) {
		t.Fatal("omitted start")
	}
	if invalidClockStart(`<domain><clock offset="variable" basis=""/></domain>`) {
		t.Fatal("basis is not start")
	}
	if invalidClockStart(`<domain></domain>`) {
		t.Fatal("omitted clock")
	}
	if !invalidClockStart(`<domain><clock offset="absolute" start=""/></domain>`) {
		t.Fatal("empty start")
	}
	if !invalidClockStart(`<domain><clock offset="absolute" start="  "/></domain>`) {
		t.Fatal("blank start")
	}
	if !invalidClockStart(`<domain><clock offset="absolute" start="-1"/></domain>`) {
		t.Fatal("negative")
	}
	if !invalidClockStart(`<domain><clock offset="absolute" start="+1"/></domain>`) {
		t.Fatal("explicit plus")
	}
	if !invalidClockStart(`<domain><clock offset="absolute" start="01"/></domain>`) {
		t.Fatal("leading zero")
	}
	if !invalidClockStart(`<domain><clock offset="absolute" start="1.5"/></domain>`) {
		t.Fatal("fraction")
	}
	if !invalidClockStart(`<domain><clock offset=" absolute " start="bad"/></domain>`) {
		t.Fatal("trimmed offset still absolute")
	}
	if invalidClockStart(`<domain><timer start=""/><clock offset="absolute" start="0"/></domain>`) {
		t.Fatal("timer start is not the clock")
	}
	nested := `<domain><clock offset="absolute" start="10"><timer start=""/></clock></domain>`
	if invalidClockStart(nested) {
		t.Fatal("nested timer start")
	}
	outside := `<clock offset="absolute" start=""/><domain><clock offset="absolute" start="0"/></domain>`
	if invalidClockStart(outside) {
		t.Fatal("clock outside domain")
	}
	if invalidClockStart("<not") {
		t.Fatal("unreadable")
	}
	if invalidClockStart("  ") {
		t.Fatal("blank document")
	}
}

func TestVMDetailRendersInvalidClockStart(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidClockStart": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidclockstart", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明时钟起点", "absolute", "不显示起点", "不改时钟", "data-tip", "没有写明时钟基准"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, `start="`) {
		t.Fatal("notice showed a start value as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidclockstart", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 start") && strings.Contains(rendered.String(), "但仍没有可用起点") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 start，偏移不是 absolute，没有时钟，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
