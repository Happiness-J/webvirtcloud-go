package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingMemoryTune(t *testing.T) {
	if !missingMemoryTune(`<domain><memtune><hard_limit>1048576</hard_limit></memtune></domain>`) {
		t.Fatal("memory hard limit without memorytune was not marked")
	}
	if !missingMemoryTune(`<domain><cputune><cachetune vcpus="0-1"><cache id="0" level="3" type="both" size="1" unit="MiB"/></cachetune></cputune></domain>`) {
		t.Fatal("cachetune without memorytune was not marked")
	}
	if !missingMemoryTune(`<domain><memtune><hard_limit>1048576</hard_limit></memtune><cputune><cachetune vcpus="0"><cache id="0" level="3"/></cachetune></cputune></domain>`) {
		t.Fatal("hard limit and cachetune without memorytune were not marked")
	}
	if !missingMemoryTune(`<domain><cputune><memorytune/></cputune></domain>`) {
		t.Fatal("memorytune without vcpus was not marked")
	}
	if !missingMemoryTune(`<domain><cputune><memorytune vcpus="  "><node id="0" bandwidth="60"/></memorytune></cputune></domain>`) {
		t.Fatal("blank memorytune vcpus was not marked")
	}
	if !missingMemoryTune(`<domain><cputune><memorytune vcpus="0-3"/></cputune></domain>`) {
		t.Fatal("memorytune without node was not marked")
	}
	if !missingMemoryTune(`<domain><cputune><memorytune vcpus="0"><node/></memorytune></cputune></domain>`) {
		t.Fatal("memorytune node without id or bandwidth was not marked")
	}
	if !missingMemoryTune(`<domain><cputune><memorytune vcpus="0"><node id="0"/></memorytune></cputune></domain>`) {
		t.Fatal("memorytune node without bandwidth was not marked")
	}
	if !missingMemoryTune(`<domain><cputune><memorytune vcpus="0"><node bandwidth="60"/></memorytune></cputune></domain>`) {
		t.Fatal("memorytune node without id was not marked")
	}
	if missingMemoryTune(`<domain><cputune><memorytune vcpus="0-3"><node id="0" bandwidth="60"/></memorytune></cputune></domain>`) {
		t.Fatal("memorytune with node bandwidth was marked")
	}
	if missingMemoryTune(`<domain><memtune><hard_limit>1048576</hard_limit></memtune><cputune><cachetune vcpus="0"><cache id="0" level="3"/></cachetune><memorytune vcpus="0-3"><node id="0" bandwidth="60"/></memorytune></cputune></domain>`) {
		t.Fatal("memorytune beside hard limit and cachetune was marked")
	}
	if missingMemoryTune("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingMemoryTune("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingMemoryTune(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemoryTune": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorytune", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存带宽分配", "cputune", "memorytune", "不受分配", "不改内存", "data-tip", "没有写明内存硬上限", "没有写明 CPU 缓存分配"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorytune", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机没有填写") {
		t.Fatal("empty data rendered the missing notice")
	}
}
