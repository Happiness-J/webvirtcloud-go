package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidSuspendToMem(t *testing.T) {
	if invalidSuspendToMem(`<domain><pm><suspend-to-mem enabled="yes"/></pm></domain>`) {
		t.Fatal("yes")
	}
	if invalidSuspendToMem(`<domain><pm><suspend-to-mem enabled=" NO "/></pm></domain>`) {
		t.Fatal("trimmed mixed case")
	}
	if invalidSuspendToMem(`<domain><pm><suspend-to-disk enabled=""/></pm></domain>`) {
		t.Fatal("disk is not mem")
	}
	if invalidSuspendToMem(`<domain><pm><suspend-to-mem/></pm></domain>`) {
		t.Fatal("omitted enabled")
	}
	if invalidSuspendToMem(`<domain><pm><suspend-to-mem enabled="yes"><foo enabled=""/></suspend-to-mem></pm></domain>`) {
		t.Fatal("nested enabled")
	}
	if invalidSuspendToMem(`<domain><clock offset="absolute" start=""/></domain>`) {
		t.Fatal("clock start is not suspend")
	}
	if invalidSuspendToMem(`<domain></domain>`) {
		t.Fatal("omitted pm")
	}
	if invalidSuspendToMem(`<domain><pm></pm></domain>`) {
		t.Fatal("omitted element")
	}
	if !invalidSuspendToMem(`<domain><pm><suspend-to-mem enabled=""/></pm></domain>`) {
		t.Fatal("empty enabled")
	}
	if !invalidSuspendToMem(`<domain><pm><suspend-to-mem enabled="  "/></pm></domain>`) {
		t.Fatal("blank enabled")
	}
	if !invalidSuspendToMem(`<domain><pm><suspend-to-mem enabled="maybe"/></pm></domain>`) {
		t.Fatal("other value")
	}
	if !invalidSuspendToMem(`<domain><pm><suspend-to-mem enabled="yes no"/></pm></domain>`) {
		t.Fatal("both words")
	}
	if !invalidSuspendToMem(`<domain><pm><suspend-to-mem enabled="on"/></pm></domain>`) {
		t.Fatal("on is not yes")
	}
	if invalidSuspendToMem(`<pm><suspend-to-mem enabled=""/></pm><domain><pm><suspend-to-mem enabled="yes"/></pm></domain>`) {
		t.Fatal("pm outside domain")
	}
	if invalidSuspendToMem(`<domain><devices><pm><suspend-to-mem enabled=""/></pm></devices></domain>`) {
		t.Fatal("pm not a direct child")
	}
	if invalidSuspendToMem("<not") {
		t.Fatal("unreadable")
	}
	if invalidSuspendToMem("  ") {
		t.Fatal("blank document")
	}
}

func TestVMDetailRendersInvalidSuspendToMem(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidSuspendToMem": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidsuspendtomem", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明挂起到内存", "suspend-to-mem", "不显示开关", "不改电源", "data-tip", "没有写明时钟起点"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, `enabled="`) {
		t.Fatal("notice showed an enabled value as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidsuspendtomem", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 enabled") && strings.Contains(rendered.String(), "但仍没有可用挂起到内存") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有该元素、没有 enabled 属性，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
