package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingEmulatorSchedPriority(t *testing.T) {
	if missingEmulatorSchedPriority(`<domain><cputune><shares>2048</shares></cputune></domain>`) {
		t.Fatal("domain shares without emulatorsched were marked")
	}
	if missingEmulatorSchedPriority(`<domain><cputune><emulatorsched scheduler="batch"/></cputune></domain>`) {
		t.Fatal("batch without priority was marked")
	}
	if missingEmulatorSchedPriority(`<domain><cputune><emulatorsched scheduler="idle"/></cputune></domain>`) {
		t.Fatal("idle without priority was marked")
	}
	if !missingEmulatorSchedPriority(`<domain><cputune><emulatorsched scheduler="fifo"/></cputune></domain>`) {
		t.Fatal("fifo without priority was not marked")
	}
	if !missingEmulatorSchedPriority(`<domain><cputune><emulatorsched scheduler="rr" priority="  "/></cputune></domain>`) {
		t.Fatal("blank rr priority was not marked")
	}
	if !missingEmulatorSchedPriority(`<domain><cputune><emulatorsched scheduler="FIFO"/></cputune></domain>`) {
		t.Fatal("uppercase fifo without priority was not marked")
	}
	if missingEmulatorSchedPriority(`<domain><cputune><emulatorsched scheduler="fifo" priority="1"/></cputune></domain>`) {
		t.Fatal("fifo with priority was marked")
	}
	if missingEmulatorSchedPriority(`<domain><cputune><emulatorsched scheduler="rr" priority="2" shares="512"/></cputune></domain>`) {
		t.Fatal("rr with priority and shares was marked")
	}
	if missingEmulatorSchedPriority("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingEmulatorSchedPriority("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingEmulatorSchedPriority(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingEmulatorSchedPriority": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingemulatorschedpriority", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明仿真线程调度优先级", "emulatorsched", "priority", "fifo", "rr", "不改 CPU", "data-tip", "没有写明仿真线程调度策略", "没有写明仿真线程调度份额"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingemulatorschedpriority", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机的 cputune") {
		t.Fatal("empty data rendered the missing notice")
	}
}
