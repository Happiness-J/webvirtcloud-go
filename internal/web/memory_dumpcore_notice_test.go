package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidMemoryDumpCore(t *testing.T) {
	for _, xmlText := range []string{
		`<domain><memory dumpCore="on">1048576</memory></domain>`,
		`<domain><memory dumpCore=" OFF ">2097152</memory></domain>`,
		`<domain><memory unit="KiB">1048576</memory></domain>`,
		`<domain><memory dumpCore="on" unit="KiB">1048576</memory><clock><timer tickpolicy="catchup"><catchup slew="fast"/></timer></clock></domain>`,
		`<domain></domain>`,
		`  `,
	} {
		if invalidMemoryDumpCore(xmlText) {
			t.Fatalf("usable or omitted dumpCore was marked: %s", xmlText)
		}
	}
	for _, xmlText := range []string{
		`<domain><memory dumpCore="">1048576</memory></domain>`,
		`<domain><memory dumpCore="   ">1048576</memory></domain>`,
		`<domain><memory dumpCore="yes">1048576</memory></domain>`,
		`<domain><memory dumpCore="true">1048576</memory></domain>`,
		`<domain><memory dumpCore="1">1048576</memory></domain>`,
		`<domain><currentMemory dumpCore="no">1048576</currentMemory><memory dumpCore="maybe">1048576</memory></domain>`,
	} {
		if !invalidMemoryDumpCore(xmlText) {
			t.Fatalf("unusable dumpCore was not marked: %s", xmlText)
		}
	}
	if invalidMemoryDumpCore(`<domain><memory dumpCore="yes"`) {
		t.Fatal("unreadable domain XML is not marked")
	}
	if invalidMemoryDumpCore(`<domain><devices><memory dumpCore="yes">1048576</memory></devices></domain>`) {
		t.Fatal("dumpCore outside domain memory is not marked")
	}
}

func TestVMDetailRendersInvalidMemoryDumpCore(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidMemoryDumpCore": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidmemorydumpcore", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存核心转储", "memory", "dumpCore", "on", "off", "不显示开关", "不改内存", "data-tip", "没有写明时钟追赶速率"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "yes") || strings.Contains(body, "1048576") {
		t.Fatal("notice showed the switch or memory size as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidmemorydumpcore", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已有 memory") && strings.Contains(rendered.String(), "但仍没有可用核心转储开关") {
		t.Fatal("empty data rendered the invalid notice")
	}
}
