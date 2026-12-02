package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingCPUShares(t *testing.T) {
	if !missingCPUShares(`<domain><cpu mode="host-passthrough" check="none"><topology sockets="1" dies="1" cores="2" threads="1"/></cpu></domain>`) {
		t.Fatal("guest without cputune was not marked")
	}
	if !missingCPUShares(`<domain><cputune><vcpupin vcpu="0" cpuset="0"/></cputune></domain>`) {
		t.Fatal("cputune without shares was not marked")
	}
	if !missingCPUShares(`<domain><cputune><vcpusched vcpus="0" scheduler="fifo" priority="1"/></cputune></domain>`) {
		t.Fatal("scheduler without shares was not marked")
	}
	if missingCPUShares(`<domain><cputune><shares>1024</shares></cputune></domain>`) {
		t.Fatal("domain shares was marked")
	}
	if missingCPUShares(`<domain><cpu mode="custom" check="full"><topology sockets="1" dies="1" cores="1" threads="1"/></cpu><features><pmu state="off"/></features><cputune><shares>2048</shares></cputune></domain>`) {
		t.Fatal("shares beside topology and checks was marked")
	}
	if missingCPUShares("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingCPUShares("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingCPUShares(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingCPUShares": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcpushares", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"CPU 没有写明调度份额", "cputune", "shares", "默认份额", "不改 CPU", "data-tip", "CPU 没有写明拓扑"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcpushares", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已写明 CPU 调度份额") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
