package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingMemoryAllocation(t *testing.T) {
	if !missingMemoryAllocation(`<domain><memtune><hard_limit unit="KiB">1048576</hard_limit></memtune></domain>`) {
		t.Fatal("hard limit without an allocation mode was not marked")
	}
	if !missingMemoryAllocation(`<domain><memoryBacking><locked/></memoryBacking></domain>`) {
		t.Fatal("locked memory without an allocation mode was not marked")
	}
	if !missingMemoryAllocation(`<domain><memoryBacking><allocation mode="  "/></memoryBacking></domain>`) {
		t.Fatal("blank allocation mode was not marked")
	}
	if !missingMemoryAllocation(`<domain><memoryBacking><allocation mode="other"/></memoryBacking></domain>`) {
		t.Fatal("unknown allocation mode was not marked")
	}
	for _, mode := range []string{"immediate", "ondemand"} {
		if missingMemoryAllocation(`<domain><memoryBacking><allocation mode="` + mode + `"/></memoryBacking></domain>`) {
			t.Fatalf("%s allocation mode was marked", mode)
		}
	}
	if missingMemoryAllocation(`<domain><memtune><hard_limit unit="KiB">1048576</hard_limit></memtune><memoryBacking><locked/><allocation mode="immediate"/></memoryBacking></domain>`) {
		t.Fatal("allocation mode beside a hard limit and locked memory was marked")
	}
	if missingMemoryAllocation("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingMemoryAllocation("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingMemoryAllocation(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryAllocation": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemoryallocation", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存分配时机", "memoryBacking", "allocation", "不改内存", "data-tip", "没有写明内存硬上限", "没有锁住客户机内存"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemoryallocation", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机没有填写") {
		t.Fatal("empty data rendered the missing notice")
	}
}
