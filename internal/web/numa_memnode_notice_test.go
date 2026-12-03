package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingNUMAMemNode(t *testing.T) {
	if !missingNUMAMemNode(`<domain><numatune><memory mode="strict" nodeset="0"/></numatune></domain>`) {
		t.Fatal("memory nodeset and mode without memnode were not marked")
	}
	if !missingNUMAMemNode(`<domain><numatune><memnode/></numatune></domain>`) {
		t.Fatal("empty memnode was not marked")
	}
	if !missingNUMAMemNode(`<domain><numatune><memnode cellid="0" nodeset="1"/></numatune></domain>`) {
		t.Fatal("memnode without mode was not marked")
	}
	if !missingNUMAMemNode(`<domain><numatune><memnode cellid="  " mode="strict" nodeset="1"/></numatune></domain>`) {
		t.Fatal("blank cell id was not marked")
	}
	if missingNUMAMemNode(`<domain><numatune><memory mode="strict" nodeset="0"/><memnode cellid="0" mode="strict" nodeset="1"/></numatune></domain>`) {
		t.Fatal("complete memnode beside memory mode was marked")
	}
	if missingNUMAMemNode(`<domain><numatune><memnode cellid="0" mode="preferred" nodeset="0-1"/></numatune></domain>`) {
		t.Fatal("preferred memnode was marked")
	}
	if missingNUMAMemNode("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingNUMAMemNode("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingNUMAMemNode(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingNUMAMemNode": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnumamemnode", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 NUMA 内存节点", "numatune", "memnode", "不改内存", "data-tip", "没有写明 NUMA 节点模式", "没有 NUMA 绑定"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnumamemnode", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机没有填写") {
		t.Fatal("empty data rendered the missing notice")
	}
}
