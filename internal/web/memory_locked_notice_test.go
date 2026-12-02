package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestUnlockedGuestMemory(t *testing.T) {
	if !unlockedGuestMemory(`<domain><memory>1048576</memory></domain>`) {
		t.Fatal("guest without memoryBacking was not marked")
	}
	if !unlockedGuestMemory(`<domain><memoryBacking><hugepages/><nosharepages/></memoryBacking></domain>`) {
		t.Fatal("memoryBacking without locked was not marked")
	}
	if unlockedGuestMemory(`<domain><memoryBacking><locked/></memoryBacking></domain>`) {
		t.Fatal("locked element was marked")
	}
	if unlockedGuestMemory(`<domain><memoryBacking><locked/><nosharepages/></memoryBacking></domain>`) {
		t.Fatal("locked beside nosharepages was marked")
	}
	if unlockedGuestMemory("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if unlockedGuestMemory("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersUnlockedGuestMemory(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"UnlockedGuestMemory": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "unlockedguestmemory", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有锁住客户机内存", "locked", "换出", "不改内存", "data-tip", "大页内存", "共享页面"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "unlockedguestmemory", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已锁住客户机内存") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
