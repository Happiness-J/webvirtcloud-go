package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingCPUCacheTune(t *testing.T) {
	if !missingCPUCacheTune(`<domain><cputune><vcpupin vcpu="0" cpuset="0-1"/></cputune></domain>`) {
		t.Fatal("vcpupin without cachetune was not marked")
	}
	if !missingCPUCacheTune(`<domain><cputune><period>100000</period><quota>50000</quota></cputune></domain>`) {
		t.Fatal("vCPU period without cachetune was not marked")
	}
	if !missingCPUCacheTune(`<domain><cputune><vcpupin vcpu="0" cpuset="0"/><period>100000</period><quota>-1</quota></cputune></domain>`) {
		t.Fatal("vCPU pin and period without cachetune were not marked")
	}
	if !missingCPUCacheTune(`<domain><cputune><cachetune/></cputune></domain>`) {
		t.Fatal("cachetune without vcpus was not marked")
	}
	if !missingCPUCacheTune(`<domain><cputune><cachetune vcpus="  "><cache id="0" level="3" type="both" size="1" unit="MiB"/></cachetune></cputune></domain>`) {
		t.Fatal("blank cachetune vcpus was not marked")
	}
	if !missingCPUCacheTune(`<domain><cputune><cachetune vcpus="0-1"/></cputune></domain>`) {
		t.Fatal("cachetune without cache was not marked")
	}
	if !missingCPUCacheTune(`<domain><cputune><cachetune vcpus="0"><cache/></cachetune></cputune></domain>`) {
		t.Fatal("cachetune cache without id or level was not marked")
	}
	if missingCPUCacheTune(`<domain><cputune><cachetune vcpus="0-1"><cache id="0" level="3" type="both" size="1" unit="MiB"/></cachetune></cputune></domain>`) {
		t.Fatal("cachetune with id was marked")
	}
	if missingCPUCacheTune(`<domain><cputune><vcpupin vcpu="0" cpuset="0"/><period>100000</period><quota>50000</quota><cachetune vcpus="0"><cache level="3" type="code" size="512" unit="KiB"/></cachetune></cputune></domain>`) {
		t.Fatal("cachetune beside vCPU pin and period was marked")
	}
	if missingCPUCacheTune("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingCPUCacheTune("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingCPUCacheTune(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingCPUCacheTune": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcpucachetune", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 CPU 缓存分配", "cputune", "cachetune", "默认方式", "不改 CPU", "data-tip", "CPU 没有写明调度周期", "没有绑定 vCPU"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcpucachetune", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已写明 CPU 缓存分配") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
