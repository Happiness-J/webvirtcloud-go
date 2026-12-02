package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingMemorySoftLimit(t *testing.T) {
	if !missingMemorySoftLimit(`<domain><memory unit="KiB">4194304</memory><currentMemory unit="KiB">2097152</currentMemory></domain>`) {
		t.Fatal("guest without memtune was not marked")
	}
	if !missingMemorySoftLimit(`<domain><memtune><hard_limit unit="KiB">8388608</hard_limit></memtune></domain>`) {
		t.Fatal("hard_limit without soft_limit was not marked")
	}
	if !missingMemorySoftLimit(`<domain><memtune><min_guarantee>1048576</min_guarantee></memtune></domain>`) {
		t.Fatal("min_guarantee without soft_limit was not marked")
	}
	if missingMemorySoftLimit(`<domain><memtune><soft_limit unit="KiB">1048576</soft_limit></memtune></domain>`) {
		t.Fatal("soft_limit element was marked")
	}
	if missingMemorySoftLimit(`<domain><memory unit="KiB">4194304</memory><memtune><hard_limit>8388608</hard_limit><soft_limit>1048576</soft_limit></memtune></domain>`) {
		t.Fatal("soft_limit beside a hard limit was marked")
	}
	if missingMemorySoftLimit("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingMemorySoftLimit("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingMemorySoftLimit(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemorySoftLimit": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorysoftlimit", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存软上限", "soft_limit", "硬上限", "不改内存", "data-tip", "没有写明内存硬上限", "内存没有设置上限"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorysoftlimit", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已写明内存软上限") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
