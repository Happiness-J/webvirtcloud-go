package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidClockCatchupSlew(t *testing.T) {
	for _, xmlText := range []string{
		`<domain><clock><timer name="rtc" tickpolicy="catchup"><catchup slew="120"/></timer></clock></domain>`,
		`<domain><clock><timer name="rtc" tickpolicy=" CATCHUP "><catchup slew=" 0 "/></timer></clock></domain>`,
		`<domain><clock><timer name="pit" tickpolicy="delay"><catchup slew="fast"/></timer></clock></domain>`,
		`<domain><clock><timer name="rtc" tickpolicy="catchup"><catchup threshold="10"/></timer></clock></domain>`,
		`<domain><clock><timer name="rtc" tickpolicy="catchup"/></clock></domain>`,
		`<domain><clock offset="utc"/></domain>`,
		`<domain><features><hpt><maxpagesize unit="KiB">2048</maxpagesize></hpt></features></domain>`,
		`<domain></domain>`,
		`  `,
	} {
		if invalidClockCatchupSlew(xmlText) {
			t.Fatalf("usable or omitted catchup slew was marked: %s", xmlText)
		}
	}
	for _, xmlText := range []string{
		`<domain><clock><timer name="rtc" tickpolicy="catchup"><catchup slew=""/></timer></clock></domain>`,
		`<domain><clock><timer name="rtc" tickpolicy="catchup"><catchup slew="   "/></timer></clock></domain>`,
		`<domain><clock><timer name="rtc" tickpolicy="catchup"><catchup slew="-1"/></timer></clock></domain>`,
		`<domain><clock><timer name="rtc" tickpolicy="catchup"><catchup slew="+8"/></timer></clock></domain>`,
		`<domain><clock><timer name="rtc" tickpolicy="catchup"><catchup slew="1.5"/></timer></clock></domain>`,
		`<domain><clock><timer name="rtc" tickpolicy="catchup"><catchup slew="fast"/></timer></clock></domain>`,
		`<domain><clock><timer name="hpet" tickpolicy="merge"/><timer name="rtc" tickpolicy="catchup"><catchup slew="120"/></timer><timer name="pit" tickpolicy="catchup"><catchup slew="none"/></timer></clock></domain>`,
	} {
		if !invalidClockCatchupSlew(xmlText) {
			t.Fatalf("unusable catchup slew was not marked: %s", xmlText)
		}
	}
	if invalidClockCatchupSlew(`<domain><clock><timer tickpolicy="catchup"><catchup slew="fast"`) {
		t.Fatal("unreadable domain XML is not marked")
	}
	if invalidClockCatchupSlew(`<domain><devices><clock><timer tickpolicy="catchup"><catchup slew="fast"/></timer></clock></devices></domain>`) {
		t.Fatal("catchup slew outside the domain clock is not marked")
	}
}

func TestVMDetailRendersInvalidClockCatchupSlew(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidClockCatchupSlew": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidclockcatchupslew", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明时钟追赶速率", "tickpolicy", "catchup", "slew", "非负整数", "不显示速率", "不改时钟", "data-tip", "没有写明哈希页表最大页"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "120") || strings.Contains(body, "slew=\"fast\"") {
		t.Fatal("notice showed the rate as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidclockcatchupslew", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已有 tickpolicy") && strings.Contains(rendered.String(), "但仍没有可用追赶速率") {
		t.Fatal("empty data rendered the invalid notice")
	}
}
