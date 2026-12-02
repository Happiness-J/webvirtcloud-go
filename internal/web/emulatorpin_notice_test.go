package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingEmulatorPin(t *testing.T) {
	if !missingEmulatorPin(`<domain><cpu mode="host-passthrough" check="none"><topology sockets="1" dies="1" cores="2" threads="1"/></cpu></domain>`) {
		t.Fatal("guest without cputune was not marked")
	}
	if !missingEmulatorPin(`<domain><cputune><shares>1024</shares><period>100000</period><quota>50000</quota></cputune></domain>`) {
		t.Fatal("shares, period, and quota without emulatorpin were not marked")
	}
	if !missingEmulatorPin(`<domain><cputune><vcpupin vcpu="0" cpuset="0-1"/></cputune></domain>`) {
		t.Fatal("per-vCPU pin without emulatorpin was not marked")
	}
	if !missingEmulatorPin(`<domain><cputune><emulatorpin/></cputune></domain>`) {
		t.Fatal("emulatorpin without cpuset was not marked")
	}
	if !missingEmulatorPin(`<domain><cputune><emulatorpin cpuset="  "/></cputune></domain>`) {
		t.Fatal("blank emulatorpin cpuset was not marked")
	}
	if missingEmulatorPin(`<domain><cputune><emulatorpin cpuset="2-3"/></cputune></domain>`) {
		t.Fatal("emulatorpin cpuset was marked")
	}
	if missingEmulatorPin(`<domain><cputune><shares>2048</shares><vcpupin vcpu="0" cpuset="0"/><emulatorpin cpuset="1,3"/></cputune><cpu mode="custom" check="full"><topology sockets="1" dies="1" cores="1" threads="1"/></cpu></domain>`) {
		t.Fatal("emulatorpin beside shares, vcpupin, and topology was marked")
	}
	if missingEmulatorPin("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingEmulatorPin("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingEmulatorPin(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingEmulatorPin": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingemulatorpin", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有绑定仿真线程", "cputune", "emulatorpin", "任意核", "不改 CPU", "data-tip", "CPU 没有写明调度份额", "CPU 没有按 NUMA 放置"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingemulatorpin", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已绑定仿真线程") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
