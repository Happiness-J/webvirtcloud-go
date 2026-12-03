package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingNUMAMemoryMode(t *testing.T) {
	if missingNUMAMemoryMode(`<domain><numatune></numatune></domain>`) {
		t.Fatal("numatune without a nodeset was marked")
	}
	if missingNUMAMemoryMode(`<domain><numatune><memnode cellid="0" mode="strict" nodeset="1"/></numatune></domain>`) {
		t.Fatal("memnode binding without memory nodeset was marked")
	}
	if !missingNUMAMemoryMode(`<domain><numatune><memory nodeset="0"/></numatune></domain>`) {
		t.Fatal("nodeset without mode was not marked")
	}
	if !missingNUMAMemoryMode(`<domain><numatune><memory nodeset="0-1" mode="  "/></numatune></domain>`) {
		t.Fatal("blank mode was not marked")
	}
	if missingNUMAMemoryMode(`<domain><numatune><memory mode="strict" nodeset="0"/></numatune></domain>`) {
		t.Fatal("strict mode was marked")
	}
	if missingNUMAMemoryMode(`<domain><numatune><memory mode="preferred" nodeset="0"/></numatune></domain>`) {
		t.Fatal("preferred mode was marked")
	}
	if missingNUMAMemoryMode(`<domain><numatune><memory mode="interleave" nodeset="0,1"/></numatune></domain>`) {
		t.Fatal("interleave mode was marked")
	}
	if missingNUMAMemoryMode(`<domain><numatune><memory mode="restrictive" nodeset="1"/></numatune></domain>`) {
		t.Fatal("restrictive mode was marked")
	}
	if missingNUMAMemoryMode("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingNUMAMemoryMode("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingNUMAMemoryMode(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingNUMAMemoryMode": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnumamemorymode", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 NUMA 节点模式", "numatune", "nodeset", "mode", "不改内存", "data-tip", "没有 NUMA 绑定"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnumamemorymode", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已填写") {
		t.Fatal("empty data rendered the missing notice")
	}
}
