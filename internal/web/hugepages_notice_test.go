package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingHugepages(t *testing.T) {
	if !missingHugepages(`<domain><memory>1048576</memory></domain>`) {
		t.Fatal("guest without memoryBacking was not marked")
	}
	if !missingHugepages(`<domain><memoryBacking><nosharepages/></memoryBacking></domain>`) {
		t.Fatal("memoryBacking without hugepages was not marked")
	}
	if missingHugepages(`<domain><memoryBacking><hugepages/></memoryBacking></domain>`) {
		t.Fatal("empty hugepages element was marked")
	}
	if missingHugepages(`<domain><memoryBacking><hugepages><page size="2048" unit="KiB"/></hugepages></memoryBacking></domain>`) {
		t.Fatal("sized hugepages were marked")
	}
	if missingHugepages("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingHugepages("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingHugepages(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHugepages": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghugepages", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开大页内存", "hugepages", "普通页", "不改内存", "data-tip", "内存气泡"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghugepages", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已打开大页内存") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
