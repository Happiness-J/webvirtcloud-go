package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingMemoryMinGuarantee(t *testing.T) {
	if !missingMemoryMinGuarantee(`<domain><memory unit="KiB">4194304</memory></domain>`) {
		t.Fatal("guest without memtune was not marked")
	}
	if !missingMemoryMinGuarantee(`<domain><memtune><hard_limit unit="KiB">8388608</hard_limit></memtune></domain>`) {
		t.Fatal("hard_limit without min_guarantee was not marked")
	}
	if !missingMemoryMinGuarantee(`<domain><memtune><soft_limit>1048576</soft_limit><swap_hard_limit>8388608</swap_hard_limit></memtune></domain>`) {
		t.Fatal("soft_limit without min_guarantee was not marked")
	}
	if missingMemoryMinGuarantee(`<domain><memtune><min_guarantee unit="KiB">1048576</min_guarantee></memtune></domain>`) {
		t.Fatal("min_guarantee element was marked")
	}
	if missingMemoryMinGuarantee(`<domain><memtune><hard_limit>8388608</hard_limit><soft_limit>2097152</soft_limit><min_guarantee>1048576</min_guarantee></memtune></domain>`) {
		t.Fatal("min_guarantee beside hard and soft limits was marked")
	}
	if missingMemoryMinGuarantee("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingMemoryMinGuarantee("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingMemoryMinGuarantee(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryMinGuarantee": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemoryminguarantee", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存最低保障", "min_guarantee", "最低内存", "不改内存", "data-tip", "没有写明内存硬上限", "没有写明内存软上限"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemoryminguarantee", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已写明内存最低保障") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
