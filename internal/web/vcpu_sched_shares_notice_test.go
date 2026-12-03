package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingVCPUSchedShares(t *testing.T) {
	if !missingVCPUSchedShares(`<domain><cputune><shares>2048</shares></cputune></domain>`) {
		t.Fatal("domain shares without vcpusched shares were not marked")
	}
	if !missingVCPUSchedShares(`<domain><cputune><vcpusched vcpus="0" scheduler="fifo" priority="1"/></cputune></domain>`) {
		t.Fatal("scheduler without shares was not marked")
	}
	if !missingVCPUSchedShares(`<domain><cputune><shares>2048</shares><vcpusched vcpus="0-1" scheduler="rr" priority="2"/></cputune></domain>`) {
		t.Fatal("domain shares and scheduler without vcpusched shares were not marked")
	}
	if !missingVCPUSchedShares(`<domain><cputune><vcpusched shares="1024"/></cputune></domain>`) {
		t.Fatal("shares without vcpus was not marked")
	}
	if !missingVCPUSchedShares(`<domain><cputune><vcpusched vcpus="  " shares="1024"/></cputune></domain>`) {
		t.Fatal("blank vcpus was not marked")
	}
	if !missingVCPUSchedShares(`<domain><cputune><vcpusched vcpus="0" shares="  "/></cputune></domain>`) {
		t.Fatal("blank shares was not marked")
	}
	if missingVCPUSchedShares(`<domain><cputune><vcpusched vcpus="0" scheduler="fifo" shares="1024"/></cputune></domain>`) {
		t.Fatal("vcpusched shares was marked")
	}
	if missingVCPUSchedShares(`<domain><cputune><shares>2048</shares><vcpusched vcpus="0-1" scheduler="rr" shares="512"/></cputune></domain>`) {
		t.Fatal("vcpusched shares beside domain shares and a scheduler was marked")
	}
	if missingVCPUSchedShares("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingVCPUSchedShares("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingVCPUSchedShares(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVCPUSchedShares": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvcpuschedshares", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 vCPU 调度份额", "cputune", "vcpusched", "shares", "默认份额", "不改 CPU", "data-tip", "CPU 没有写明调度份额", "没有写明 vCPU 调度策略"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvcpuschedshares", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机没有填写") {
		t.Fatal("empty data rendered the missing notice")
	}
}
