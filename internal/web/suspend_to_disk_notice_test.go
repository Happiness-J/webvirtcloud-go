package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidSuspendToDisk(t *testing.T) {
	if invalidSuspendToDisk(`<domain><pm><suspend-to-disk enabled="yes"/></pm></domain>`) {
		t.Fatal("yes")
	}
	if invalidSuspendToDisk(`<domain><pm><suspend-to-disk enabled=" NO "/></pm></domain>`) {
		t.Fatal("trimmed mixed case")
	}
	if invalidSuspendToDisk(`<domain><pm><suspend-to-mem enabled=""/></pm></domain>`) {
		t.Fatal("mem is not disk")
	}
	if invalidSuspendToDisk(`<domain><pm><suspend-to-disk/></pm></domain>`) {
		t.Fatal("omitted enabled")
	}
	if invalidSuspendToDisk(`<domain><pm><suspend-to-disk enabled="yes"><foo enabled=""/></suspend-to-disk></pm></domain>`) {
		t.Fatal("nested enabled")
	}
	if invalidSuspendToDisk(`<domain></domain>`) {
		t.Fatal("omitted pm")
	}
	if invalidSuspendToDisk(`<domain><pm></pm></domain>`) {
		t.Fatal("omitted element")
	}
	if !invalidSuspendToDisk(`<domain><pm><suspend-to-disk enabled=""/></pm></domain>`) {
		t.Fatal("empty enabled")
	}
	if !invalidSuspendToDisk(`<domain><pm><suspend-to-disk enabled="  "/></pm></domain>`) {
		t.Fatal("blank enabled")
	}
	if !invalidSuspendToDisk(`<domain><pm><suspend-to-disk enabled="maybe"/></pm></domain>`) {
		t.Fatal("other value")
	}
	if !invalidSuspendToDisk(`<domain><pm><suspend-to-disk enabled="yes no"/></pm></domain>`) {
		t.Fatal("both words")
	}
	if !invalidSuspendToDisk(`<domain><pm><suspend-to-disk enabled="on"/></pm></domain>`) {
		t.Fatal("on is not yes")
	}
	if invalidSuspendToDisk(`<pm><suspend-to-disk enabled=""/></pm><domain><pm><suspend-to-disk enabled="yes"/></pm></domain>`) {
		t.Fatal("pm outside domain")
	}
	if invalidSuspendToDisk(`<domain><devices><pm><suspend-to-disk enabled=""/></pm></devices></domain>`) {
		t.Fatal("pm not a direct child")
	}
	if invalidSuspendToDisk("<not") {
		t.Fatal("unreadable")
	}
	if invalidSuspendToDisk("  ") {
		t.Fatal("blank document")
	}
}

func TestVMDetailRendersInvalidSuspendToDisk(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidSuspendToDisk": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidsuspendtodisk", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明挂起到磁盘", "suspend-to-disk", "不显示开关", "不改电源", "data-tip", "没有写明挂起到内存"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, `enabled="`) {
		t.Fatal("notice showed an enabled value as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidsuspendtodisk", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 enabled") && strings.Contains(rendered.String(), "但仍没有可用挂起到磁盘") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有该元素、没有 enabled 属性，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
