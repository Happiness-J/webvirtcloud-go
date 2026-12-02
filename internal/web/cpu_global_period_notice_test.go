package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingCPUGlobalPeriod(t *testing.T) {
	if !missingCPUGlobalPeriod(`<domain><vcpu>2</vcpu></domain>`) {
		t.Fatal("guest without cputune was not marked")
	}
	if !missingCPUGlobalPeriod(`<domain><cputune><shares>1024</shares><period>100000</period><quota>50000</quota></cputune></domain>`) {
		t.Fatal("vCPU period and quota without global period and quota were not marked")
	}
	if !missingCPUGlobalPeriod(`<domain><cputune><global_period>100000</global_period></cputune></domain>`) {
		t.Fatal("global_period without global_quota was not marked")
	}
	if !missingCPUGlobalPeriod(`<domain><cputune><global_quota>50000</global_quota></cputune></domain>`) {
		t.Fatal("global_quota without global_period was not marked")
	}
	if missingCPUGlobalPeriod(`<domain><cputune><global_period>100000</global_period><global_quota>50000</global_quota></cputune></domain>`) {
		t.Fatal("global_period and global_quota together were marked")
	}
	if missingCPUGlobalPeriod(`<domain><cputune><shares>2048</shares><period>100000</period><quota>50000</quota><global_period>100000</global_period><global_quota>-1</global_quota></cputune></domain>`) {
		t.Fatal("global period beside vCPU period and shares was marked")
	}
	if missingCPUGlobalPeriod("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingCPUGlobalPeriod("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingCPUGlobalPeriod(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingCPUGlobalPeriod": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcpuglobalperiod", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"CPU 没有写明全局调度周期", "global_period", "global_quota", "默认周期", "不改 CPU", "data-tip", "CPU 没有写明调度周期", "CPU 没有写明调度份额"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcpuglobalperiod", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已同时写明 CPU 全局调度周期") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
