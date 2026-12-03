package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingMemoryAccess(t *testing.T) {
	if !missingMemoryAccess(`<domain><memoryBacking><nosharepages/></memoryBacking></domain>`) {
		t.Fatal("nosharepages without an access mode was not marked")
	}
	if !missingMemoryAccess(`<domain><memoryBacking><access mode="  "/></memoryBacking></domain>`) {
		t.Fatal("blank access mode was not marked")
	}
	if !missingMemoryAccess(`<domain><memoryBacking><access mode="other"/></memoryBacking></domain>`) {
		t.Fatal("unknown access mode was not marked")
	}
	for _, mode := range []string{"shared", "private"} {
		if missingMemoryAccess(`<domain><memoryBacking><access mode="` + mode + `"/></memoryBacking></domain>`) {
			t.Fatalf("%s access mode was marked", mode)
		}
	}
	if missingMemoryAccess(`<domain><memoryBacking><nosharepages/><access mode="private"/></memoryBacking></domain>`) {
		t.Fatal("access mode beside nosharepages was marked")
	}
	if missingMemoryAccess("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingMemoryAccess("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingMemoryAccess(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryAccess": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemoryaccess", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存访问方式", "memoryBacking", "access", "不改内存", "data-tip", "内存仍允许共享页面"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemoryaccess", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机没有填写") {
		t.Fatal("empty data rendered the missing notice")
	}
}
