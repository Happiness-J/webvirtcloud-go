package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidHPTResizing(t *testing.T) {
	for _, xmlText := range []string{
		`<domain><features><hpt resizing="enabled"/></features></domain>`,
		`<domain><features><hpt resizing=" disabled "/></features></domain>`,
		`<domain><features><hpt resizing="required"/></features></domain>`,
		`<domain><features><hpt/></features></domain>`,
		`<domain><features><acpi/></features></domain>`,
		`<domain><features><hpt><maxpagesize unit="KiB">2048</maxpagesize></hpt></features></domain>`,
		`<domain></domain>`,
		`  `,
	} {
		if invalidHPTResizing(xmlText) {
			t.Fatalf("usable or omitted resizing was marked: %s", xmlText)
		}
	}
	for _, xmlText := range []string{
		`<domain><features><hpt resizing=""/></features></domain>`,
		`<domain><features><hpt resizing="   "/></features></domain>`,
		`<domain><features><hpt resizing="on"/></features></domain>`,
		`<domain><features><hpt resizing="enabled"><maxpagesize unit="KiB"/></hpt><hpt resizing="auto"/></features></domain>`,
	} {
		if !invalidHPTResizing(xmlText) {
			t.Fatalf("unusable resizing was not marked: %s", xmlText)
		}
	}
	if invalidHPTResizing(`<domain><features><hpt resizing="enabled"`) {
		t.Fatal("unreadable domain XML is not marked")
	}
	if invalidHPTResizing(`<domain><devices><interface><hpt resizing="auto"/></interface></devices></domain>`) {
		t.Fatal("resizing outside features is not marked")
	}
}

func TestVMDetailRendersInvalidHPTResizing(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidHPTResizing": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidhptresizing", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明哈希页表大小调整", "features", "hpt", "resizing", "enabled", "disabled", "required", "不显示调整", "不改特性", "data-tip", "没有写明引导加载器参数"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "2048") || strings.Contains(body, "auto") {
		t.Fatal("notice showed the resizing value as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidhptresizing", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已有哈希页表") && strings.Contains(rendered.String(), "但仍没有可用大小调整") {
		t.Fatal("empty data rendered the invalid notice")
	}
}
