package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingCPUPeriodQuota(t *testing.T) {
	if !missingCPUPeriodQuota(`<domain><cpu mode="host-passthrough" check="none"><topology sockets="1" dies="1" cores="2" threads="1"/></cpu></domain>`) {
		t.Fatal("guest without cputune was not marked")
	}
	if !missingCPUPeriodQuota(`<domain><cputune><shares>1024</shares></cputune></domain>`) {
		t.Fatal("shares without period and quota was not marked")
	}
	if !missingCPUPeriodQuota(`<domain><cputune><period>100000</period></cputune></domain>`) {
		t.Fatal("period without quota was not marked")
	}
	if !missingCPUPeriodQuota(`<domain><cputune><quota>50000</quota></cputune></domain>`) {
		t.Fatal("quota without period was not marked")
	}
	if !missingCPUPeriodQuota(`<domain><cputune><vcpusched vcpus="0" scheduler="fifo" priority="1"/></cputune></domain>`) {
		t.Fatal("per-vCPU scheduler without domain period and quota was not marked")
	}
	if missingCPUPeriodQuota(`<domain><cputune><period>100000</period><quota>50000</quota></cputune></domain>`) {
		t.Fatal("period and quota together were marked")
	}
	if missingCPUPeriodQuota(`<domain><cputune><shares>2048</shares><period>100000</period><quota>-1</quota></cputune><cpu mode="custom" check="full"><topology sockets="1" dies="1" cores="1" threads="1"/></cpu></domain>`) {
		t.Fatal("period and quota beside shares and topology were marked")
	}
	if missingCPUPeriodQuota("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingCPUPeriodQuota("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingCPUPeriodQuota(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingCPUPeriodQuota": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcpuperiodquota", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"CPU 没有写明调度周期", "cputune", "period", "quota", "默认周期", "不改 CPU", "data-tip", "CPU 没有写明调度份额"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcpuperiodquota", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已同时写明 CPU 调度周期") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
