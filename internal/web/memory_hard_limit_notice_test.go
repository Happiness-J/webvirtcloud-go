package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingMemoryHardLimit(t *testing.T) {
	if !missingMemoryHardLimit(`<domain><memory unit="KiB">4194304</memory><currentMemory unit="KiB">2097152</currentMemory></domain>`) {
		t.Fatal("guest without memtune was not marked")
	}
	if !missingMemoryHardLimit(`<domain><memtune><soft_limit>1048576</soft_limit></memtune></domain>`) {
		t.Fatal("memtune without hard_limit was not marked")
	}
	if missingMemoryHardLimit(`<domain><memtune><hard_limit unit="KiB">8388608</hard_limit></memtune></domain>`) {
		t.Fatal("hard_limit element was marked")
	}
	if missingMemoryHardLimit(`<domain><memory unit="KiB">4194304</memory><memtune><hard_limit>8388608</hard_limit></memtune></domain>`) {
		t.Fatal("hard_limit beside a memory ceiling was marked")
	}
	if missingMemoryHardLimit("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingMemoryHardLimit("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingMemoryHardLimit(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryHardLimit": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemoryhardlimit", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存硬上限", "hard_limit", "宿主机", "不改内存", "data-tip", "内存没有设置上限"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemoryhardlimit", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已写明内存硬上限") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
