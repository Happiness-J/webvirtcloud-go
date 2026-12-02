package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestSharedGuestPages(t *testing.T) {
	if !sharedGuestPages(`<domain><memory>1048576</memory></domain>`) {
		t.Fatal("guest without memoryBacking was not marked")
	}
	if !sharedGuestPages(`<domain><memoryBacking><hugepages/></memoryBacking></domain>`) {
		t.Fatal("memoryBacking without nosharepages was not marked")
	}
	if sharedGuestPages(`<domain><memoryBacking><nosharepages/></memoryBacking></domain>`) {
		t.Fatal("nosharepages element was marked")
	}
	if sharedGuestPages(`<domain><memoryBacking><nosharepages/><hugepages/></memoryBacking></domain>`) {
		t.Fatal("nosharepages beside hugepages was marked")
	}
	if sharedGuestPages("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if sharedGuestPages("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersSharedGuestPages(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"SharedGuestPages": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "sharedguestpages", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"内存仍允许共享页面", "nosharepages", "合并共享", "不改内存", "data-tip", "大页内存"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "sharedguestpages", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已禁止共享页面") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
