package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidHPTMaxPageSize(t *testing.T) {
	for _, unit := range []string{"b", "bytes", "KB", "K", "KiB", "MB", "M", "MiB", "GB", "G", "GiB", "TB", "T", "TiB", "PB", "P", "PiB", "EB", "E", "EiB", " mib "} {
		xmlText := `<domain><features><hpt><maxpagesize unit="` + unit + `">2048</maxpagesize></hpt></features></domain>`
		if invalidHPTMaxPageSize(xmlText) {
			t.Fatalf("known unit was marked: %s", unit)
		}
	}
	for _, xmlText := range []string{
		`<domain><features><hpt><maxpagesize unit="KiB"> 0 </maxpagesize></hpt></features></domain>`,
		`<domain><features><hpt resizing="auto"/></features></domain>`,
		`<domain><features><acpi/></features></domain>`,
		`<domain></domain>`,
		`  `,
	} {
		if invalidHPTMaxPageSize(xmlText) {
			t.Fatalf("usable or omitted max page size was marked: %s", xmlText)
		}
	}
	for _, xmlText := range []string{
		`<domain><features><hpt resizing="enabled"><maxpagesize/></hpt></features></domain>`,
		`<domain><features><hpt><maxpagesize unit="KiB"></maxpagesize></hpt></features></domain>`,
		`<domain><features><hpt><maxpagesize unit="KiB">   </maxpagesize></hpt></features></domain>`,
		`<domain><features><hpt><maxpagesize unit="KiB">-1</maxpagesize></hpt></features></domain>`,
		`<domain><features><hpt><maxpagesize unit="KiB">1.5</maxpagesize></hpt></features></domain>`,
		`<domain><features><hpt><maxpagesize unit="KiB">page</maxpagesize></hpt></features></domain>`,
		`<domain><features><hpt><maxpagesize>2048</maxpagesize></hpt></features></domain>`,
		`<domain><features><hpt><maxpagesize unit="">2048</maxpagesize></hpt></features></domain>`,
		`<domain><features><hpt><maxpagesize unit="pages">2048</maxpagesize></hpt></features></domain>`,
		`<domain><features><hpt resizing="enabled"><maxpagesize unit="KiB">2048</maxpagesize></hpt><hpt><maxpagesize unit="KiB">none</maxpagesize></hpt></features></domain>`,
	} {
		if !invalidHPTMaxPageSize(xmlText) {
			t.Fatalf("unusable max page size was not marked: %s", xmlText)
		}
	}
	if invalidHPTMaxPageSize(`<domain><features><hpt><maxpagesize unit="KiB">2048`) {
		t.Fatal("unreadable domain XML is not marked")
	}
	if invalidHPTMaxPageSize(`<domain><devices><interface><hpt><maxpagesize unit="pages">2048</maxpagesize></hpt></interface></devices></domain>`) {
		t.Fatal("max page size outside features is not marked")
	}
}

func TestVMDetailRendersInvalidHPTMaxPageSize(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidHPTMaxPageSize": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidhptmaxpagesize", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明哈希页表最大页", "features", "hpt", "maxpagesize", "非负整数", "KiB", "EiB", "不显示页大小", "不改特性", "data-tip", "没有写明哈希页表大小调整"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "2048") || strings.Contains(body, "unit=\"pages\"") {
		t.Fatal("notice showed the page size as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidhptmaxpagesize", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已有哈希页表") && strings.Contains(rendered.String(), "但仍没有可用最大页") {
		t.Fatal("empty data rendered the invalid notice")
	}
}
