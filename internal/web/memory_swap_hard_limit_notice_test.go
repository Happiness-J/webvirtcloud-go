package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingMemorySwapHardLimit(t *testing.T) {
	if !missingMemorySwapHardLimit(`<domain><memory unit="KiB">4194304</memory></domain>`) {
		t.Fatal("guest without memtune was not marked")
	}
	if !missingMemorySwapHardLimit(`<domain><memtune><hard_limit unit="KiB">8388608</hard_limit></memtune></domain>`) {
		t.Fatal("hard_limit without swap_hard_limit was not marked")
	}
	if !missingMemorySwapHardLimit(`<domain><memoryBacking><locked/></memoryBacking><memtune><soft_limit>1048576</soft_limit></memtune></domain>`) {
		t.Fatal("locked memory and soft_limit without swap_hard_limit were not marked")
	}
	if missingMemorySwapHardLimit(`<domain><memtune><swap_hard_limit unit="KiB">8388608</swap_hard_limit></memtune></domain>`) {
		t.Fatal("swap_hard_limit element was marked")
	}
	if missingMemorySwapHardLimit(`<domain><memoryBacking><locked/></memoryBacking><memtune><hard_limit>8388608</hard_limit><swap_hard_limit>4194304</swap_hard_limit></memtune></domain>`) {
		t.Fatal("swap_hard_limit beside a hard limit was marked")
	}
	if missingMemorySwapHardLimit("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingMemorySwapHardLimit("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingMemorySwapHardLimit(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemorySwapHardLimit": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemoryswaphardlimit", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明交换硬上限", "swap_hard_limit", "交换区", "不改内存", "data-tip", "没有写明内存硬上限", "没有锁住客户机内存"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemoryswaphardlimit", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已写明交换硬上限") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
