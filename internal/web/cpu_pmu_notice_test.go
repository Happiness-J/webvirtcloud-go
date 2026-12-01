package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestOpenCPUPMU(t *testing.T) {
	blank := openCPUPMU(`<domain></domain>`)
	if blank == nil || blank.PMU != "未填写" {
		t.Fatalf("missing cpu: %#v", blank)
	}
	empty := openCPUPMU(`<domain><cpu mode="host-passthrough" check="none" migratable="off"/></domain>`)
	if empty == nil || empty.PMU != "未填写" {
		t.Fatalf("missing pmu: %#v", empty)
	}
	on := openCPUPMU(`<domain><cpu mode="host-model" pmu="on"/></domain>`)
	if on == nil || on.PMU != "on" {
		t.Fatalf("on: %#v", on)
	}
	padded := openCPUPMU(`<domain><cpu mode="custom" pmu=" ON " check="none" migratable="off"><model>Skylake-Client</model></cpu></domain>`)
	if padded == nil || padded.PMU != "on" {
		t.Fatalf("padded on: %#v", padded)
	}
	if openCPUPMU(`<domain><cpu mode="host-model" pmu="off"/></domain>`) != nil {
		t.Fatal("pmu off was marked")
	}
	if openCPUPMU(`<domain><cpu mode="custom" pmu=" OFF " check="partial" migratable="on"/></domain>`) != nil {
		t.Fatal("padded off was marked")
	}
	if openCPUPMU("<not") != nil {
		t.Fatal("invalid XML was marked")
	}
	if openCPUPMU("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersOpenCPUPMU(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"OpenCPUPMU": &cpuPMUNotice{PMU: "on"},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "opencpupmu", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"CPU 没有关闭性能计数", "on", "pmu", "off", "不改 CPU", "data-tip", "特性检查", "迁移检查", "host-passthrough"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "opencpupmu", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已把 pmu 写成 off") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
