package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidClockAdjustment(t *testing.T) {
	if invalidClockAdjustment(`<domain><clock offset="utc" adjustment="3600"/></domain>`) {
		t.Fatal("signed whole number")
	}
	if invalidClockAdjustment(`<domain><clock offset="utc" adjustment="-3600"/></domain>`) {
		t.Fatal("negative whole number")
	}
	if invalidClockAdjustment(`<domain><clock offset="utc" adjustment="+3600"/></domain>`) {
		t.Fatal("explicit plus")
	}
	if invalidClockAdjustment(`<domain><clock offset="localtime" adjustment=" reset "/></domain>`) {
		t.Fatal("trimmed reset")
	}
	if invalidClockAdjustment(`<domain><clock offset="utc"/></domain>`) {
		t.Fatal("omitted adjustment")
	}
	if invalidClockAdjustment(`<domain><clock offset="localtime"/></domain>`) {
		t.Fatal("local offset without adjustment")
	}
	if invalidClockAdjustment(`<domain></domain>`) {
		t.Fatal("omitted clock")
	}
	if !invalidClockAdjustment(`<domain><clock offset="utc" adjustment=""/></domain>`) {
		t.Fatal("empty adjustment")
	}
	if !invalidClockAdjustment(`<domain><clock offset="utc" adjustment="  "/></domain>`) {
		t.Fatal("blank adjustment")
	}
	if !invalidClockAdjustment(`<domain><clock offset="utc" adjustment="3600s"/></domain>`) {
		t.Fatal("unit is not a whole number")
	}
	if !invalidClockAdjustment(`<domain><clock offset="utc" adjustment="3.5"/></domain>`) {
		t.Fatal("fraction")
	}
	if !invalidClockAdjustment(`<domain><clock offset="utc" adjustment="+ 3600"/></domain>`) {
		t.Fatal("space after sign")
	}
	if !invalidClockAdjustment(`<domain><clock offset="utc" adjustment="--1"/></domain>`) {
		t.Fatal("double sign")
	}
	if !invalidClockAdjustment(`<domain><clock offset="variable" adjustment="reset"/></domain>`) {
		t.Fatal("reset is only valid beside utc or localtime")
	}
	if invalidClockAdjustment(`<domain><timer adjustment=""/><clock offset="utc" adjustment="0"/></domain>`) {
		t.Fatal("timer adjustment is not the clock")
	}
	nested := `<domain><clock offset="utc" adjustment="1"><timer name="rtc" adjustment=""/></clock></domain>`
	if invalidClockAdjustment(nested) {
		t.Fatal("nested timer adjustment")
	}
	outside := `<clock offset="utc" adjustment=""/><domain><clock offset="utc" adjustment="1"/></domain>`
	if invalidClockAdjustment(outside) {
		t.Fatal("clock outside domain")
	}
	if invalidClockAdjustment("<not") {
		t.Fatal("unreadable")
	}
	if invalidClockAdjustment("  ") {
		t.Fatal("blank document")
	}
}

func TestVMDetailRendersInvalidClockAdjustment(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidClockAdjustment": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidclockadjustment", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明时钟调整", "adjustment", "reset", "不显示调整值", "不改时钟", "data-tip", "时钟没有使用 UTC"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "3600") {
		t.Fatal("notice showed an adjustment")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidclockadjustment", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写 adjustment") && strings.Contains(rendered.String(), "但仍没有可用调整") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 adjustment，没有时钟，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
