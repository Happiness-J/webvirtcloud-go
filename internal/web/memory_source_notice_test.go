package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingMemorySource(t *testing.T) {
	if !missingMemorySource(`<domain><memoryBacking><hugepages/></memoryBacking></domain>`) {
		t.Fatal("hugepages without a source type were not marked")
	}
	if !missingMemorySource(`<domain><memoryBacking><locked/></memoryBacking></domain>`) {
		t.Fatal("locked memory without a source type was not marked")
	}
	if !missingMemorySource(`<domain><memoryBacking><source type="  "/></memoryBacking></domain>`) {
		t.Fatal("blank source type was not marked")
	}
	if !missingMemorySource(`<domain><memoryBacking><source type="other"/></memoryBacking></domain>`) {
		t.Fatal("unknown source type was not marked")
	}
	for _, kind := range []string{"file", "anonymous", "memfd"} {
		if missingMemorySource(`<domain><memoryBacking><source type="` + kind + `"/></memoryBacking></domain>`) {
			t.Fatalf("%s source was marked", kind)
		}
	}
	if missingMemorySource(`<domain><memoryBacking><hugepages/><locked/><source type="memfd"/></memoryBacking></domain>`) {
		t.Fatal("source beside hugepages and locked memory was marked")
	}
	if missingMemorySource("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingMemorySource("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingMemorySource(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingMemorySource": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorysource", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存来源", "memoryBacking", "source", "不改内存", "data-tip", "没有打开大页内存", "没有锁住客户机内存"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingmemorysource", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机没有填写") {
		t.Fatal("empty data rendered the missing notice")
	}
}
