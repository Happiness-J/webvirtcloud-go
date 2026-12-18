package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidClockBasis(t *testing.T) {
	if invalidClockBasis(`<domain><clock offset="variable" basis="utc"/></domain>`) {
		t.Fatal("utc")
	}
	if invalidClockBasis(`<domain><clock offset="VARIABLE" basis=" LOCALTIME "/></domain>`) {
		t.Fatal("trimmed mixed case")
	}
	if invalidClockBasis(`<domain><clock offset="variable" basis="Utc"/></domain>`) {
		t.Fatal("mixed case utc")
	}
	if invalidClockBasis(`<domain><clock offset="timezone" basis=""/></domain>`) {
		t.Fatal("offset is not variable")
	}
	if invalidClockBasis(`<domain><clock offset="variable"/></domain>`) {
		t.Fatal("omitted basis")
	}
	if invalidClockBasis(`<domain><clock offset="timezone" timezone=""/></domain>`) {
		t.Fatal("timezone is not basis")
	}
	if invalidClockBasis(`<domain></domain>`) {
		t.Fatal("omitted clock")
	}
	if !invalidClockBasis(`<domain><clock offset="variable" basis=""/></domain>`) {
		t.Fatal("empty basis")
	}
	if !invalidClockBasis(`<domain><clock offset="variable" basis="  "/></domain>`) {
		t.Fatal("blank basis")
	}
	if !invalidClockBasis(`<domain><clock offset="variable" basis="reset"/></domain>`) {
		t.Fatal("reset")
	}
	if !invalidClockBasis(`<domain><clock offset="variable" basis="utc localtime"/></domain>`) {
		t.Fatal("both values")
	}
	if !invalidClockBasis(`<domain><clock offset=" variable " basis="bad"/></domain>`) {
		t.Fatal("trimmed offset still variable")
	}
	if invalidClockBasis(`<domain><timer basis=""/><clock offset="variable" basis="utc"/></domain>`) {
		t.Fatal("timer basis is not the clock")
	}
	nested := `<domain><clock offset="variable" basis="localtime"><timer basis=""/></clock></domain>`
	if invalidClockBasis(nested) {
		t.Fatal("nested timer basis")
	}
	outside := `<clock offset="variable" basis=""/><domain><clock offset="variable" basis="utc"/></domain>`
	if invalidClockBasis(outside) {
		t.Fatal("clock outside domain")
	}
	if invalidClockBasis("<not") {
		t.Fatal("unreadable")
	}
	if invalidClockBasis("  ") {
		t.Fatal("blank document")
	}
}

func TestVMDetailRendersInvalidClockBasis(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidClockBasis": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidclockbasis", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明时钟基准", "variable", "不显示基准", "不改时钟", "data-tip", "没有写明时钟时区"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "localtime") && strings.Contains(body, "basis=\"localtime\"") {
		t.Fatal("notice showed a basis value as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidclockbasis", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 basis") && strings.Contains(rendered.String(), "但仍没有可用基准") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 basis，偏移不是 variable，没有时钟，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
