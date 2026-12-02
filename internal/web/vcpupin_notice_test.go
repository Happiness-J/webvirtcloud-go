package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingVCPUPin(t *testing.T) {
	if !missingVCPUPin(`<domain><cpu mode="host-passthrough" check="none"><topology sockets="1" dies="1" cores="2" threads="1"/></cpu></domain>`) {
		t.Fatal("guest without cputune was not marked")
	}
	if !missingVCPUPin(`<domain><cputune><emulatorpin cpuset="2-3"/></cputune></domain>`) {
		t.Fatal("emulatorpin without vcpupin was not marked")
	}
	if !missingVCPUPin(`<domain><cputune><iothreadpin iothread="1" cpuset="0-1"/><vcpusched vcpus="0" scheduler="fifo" priority="1"/></cputune></domain>`) {
		t.Fatal("iothreadpin and vcpusched without vcpupin were not marked")
	}
	if !missingVCPUPin(`<domain><cputune><shares>1024</shares><period>100000</period><quota>50000</quota></cputune></domain>`) {
		t.Fatal("shares and period without vcpupin were not marked")
	}
	if !missingVCPUPin(`<domain><cputune><vcpupin/></cputune></domain>`) {
		t.Fatal("vcpupin without vcpu and cpuset was not marked")
	}
	if !missingVCPUPin(`<domain><cputune><vcpupin vcpu="0"/></cputune></domain>`) {
		t.Fatal("vcpupin without cpuset was not marked")
	}
	if !missingVCPUPin(`<domain><cputune><vcpupin cpuset="0-1"/></cputune></domain>`) {
		t.Fatal("vcpupin without vcpu was not marked")
	}
	if !missingVCPUPin(`<domain><cputune><vcpupin vcpu="  " cpuset="  "/></cputune></domain>`) {
		t.Fatal("blank vcpupin attributes were not marked")
	}
	if missingVCPUPin(`<domain><cputune><vcpupin vcpu="0" cpuset="2-3"/></cputune></domain>`) {
		t.Fatal("vcpupin with vcpu and cpuset was marked")
	}
	if missingVCPUPin(`<domain><cputune><shares>2048</shares><emulatorpin cpuset="0"/><iothreadpin iothread="1" cpuset="1"/><vcpusched vcpus="0" scheduler="rr"/><vcpupin vcpu="0" cpuset="2,3"/></cputune></domain>`) {
		t.Fatal("vcpupin beside emulator, IO thread, and scheduler pins was marked")
	}
	if missingVCPUPin("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingVCPUPin("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingVCPUPin(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVCPUPin": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvcpupin", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有绑定 vCPU", "cputune", "vcpupin", "任意核", "不改 CPU", "data-tip", "没有绑定仿真线程", "没有绑定 IO 线程"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvcpupin", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已绑定 vCPU") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
