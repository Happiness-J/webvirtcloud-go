package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingVCPUSchedPriority(t *testing.T) {
	if missingVCPUSchedPriority(`<domain><cputune><shares>2048</shares></cputune></domain>`) {
		t.Fatal("domain shares without vcpusched were marked")
	}
	if missingVCPUSchedPriority(`<domain><cputune><vcpusched vcpus="0" scheduler="batch"/></cputune></domain>`) {
		t.Fatal("batch without priority was marked")
	}
	if missingVCPUSchedPriority(`<domain><cputune><vcpusched vcpus="0" scheduler="idle"/></cputune></domain>`) {
		t.Fatal("idle without priority was marked")
	}
	if !missingVCPUSchedPriority(`<domain><cputune><vcpusched vcpus="0" scheduler="fifo"/></cputune></domain>`) {
		t.Fatal("fifo without priority was not marked")
	}
	if !missingVCPUSchedPriority(`<domain><cputune><vcpusched vcpus="0-1" scheduler="rr" priority="  "/></cputune></domain>`) {
		t.Fatal("blank rr priority was not marked")
	}
	if !missingVCPUSchedPriority(`<domain><cputune><vcpusched vcpus="0" scheduler="FIFO"/></cputune></domain>`) {
		t.Fatal("uppercase fifo without priority was not marked")
	}
	if missingVCPUSchedPriority(`<domain><cputune><vcpusched vcpus="0" scheduler="fifo" priority="1"/></cputune></domain>`) {
		t.Fatal("fifo with priority was marked")
	}
	if missingVCPUSchedPriority(`<domain><cputune><vcpusched vcpus="0" scheduler="rr" priority="2" shares="512"/></cputune></domain>`) {
		t.Fatal("rr with priority and shares was marked")
	}
	if missingVCPUSchedPriority("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingVCPUSchedPriority("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingVCPUSchedPriority(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVCPUSchedPriority": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvcpuschedpriority", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 vCPU 调度优先级", "vcpusched", "priority", "fifo", "rr", "不改 CPU", "data-tip", "没有写明 vCPU 调度策略", "没有写明 vCPU 调度份额"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvcpuschedpriority", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机的 cputune") {
		t.Fatal("empty data rendered the missing notice")
	}
}
