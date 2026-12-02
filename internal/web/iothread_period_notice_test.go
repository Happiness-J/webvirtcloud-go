package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingIOThreadPeriod(t *testing.T) {
	if !missingIOThreadPeriod(`<domain><vcpu>2</vcpu></domain>`) {
		t.Fatal("domain without cputune was not marked")
	}
	if !missingIOThreadPeriod(`<domain><cputune><global_period>100000</global_period><global_quota>50000</global_quota><iothreadpin iothread="1" cpuset="0-1"/></cputune></domain>`) {
		t.Fatal("global period and iothread pin without iothread period was not marked")
	}
	if !missingIOThreadPeriod(`<domain><cputune><iothread_period>100000</iothread_period></cputune></domain>`) {
		t.Fatal("iothread_period without iothread_quota was not marked")
	}
	if !missingIOThreadPeriod(`<domain><cputune><iothread_quota>50000</iothread_quota></cputune></domain>`) {
		t.Fatal("iothread_quota without iothread_period was not marked")
	}
	if missingIOThreadPeriod(`<domain><cputune><iothread_period>100000</iothread_period><iothread_quota>50000</iothread_quota></cputune></domain>`) {
		t.Fatal("iothread_period and iothread_quota together were marked")
	}
	if missingIOThreadPeriod(`<domain><cputune><shares>2048</shares><global_period>100000</global_period><global_quota>-1</global_quota><iothreadpin iothread="1" cpuset="2"/><iothread_period>100000</iothread_period><iothread_quota>-1</iothread_quota></cputune></domain>`) {
		t.Fatal("iothread period beside pin and global period was marked")
	}
	if missingIOThreadPeriod("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingIOThreadPeriod("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingIOThreadPeriod(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingIOThreadPeriod": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingiothreadperiod", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 IO 线程调度周期", "iothread_period", "iothread_quota", "默认周期", "不改 CPU", "data-tip", "没有绑定 IO 线程", "CPU 没有写明全局调度周期"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingiothreadperiod", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已同时写明 IO 线程调度周期") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
