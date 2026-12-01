package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestOpenCPUMigratable(t *testing.T) {
	blank := openCPUMigratable(`<domain></domain>`)
	if blank == nil || blank.Migratable != "未填写" {
		t.Fatalf("missing cpu: %#v", blank)
	}
	empty := openCPUMigratable(`<domain><cpu mode="host-passthrough" check="none"/></domain>`)
	if empty == nil || empty.Migratable != "未填写" {
		t.Fatalf("missing migratable: %#v", empty)
	}
	on := openCPUMigratable(`<domain><cpu mode="host-model" migratable="on"/></domain>`)
	if on == nil || on.Migratable != "on" {
		t.Fatalf("on: %#v", on)
	}
	padded := openCPUMigratable(`<domain><cpu mode="custom" migratable=" ON " check="none"><model>Skylake-Client</model></cpu></domain>`)
	if padded == nil || padded.Migratable != "on" {
		t.Fatalf("padded on: %#v", padded)
	}
	if openCPUMigratable(`<domain><cpu mode="host-model" migratable="off"/></domain>`) != nil {
		t.Fatal("migratable off was marked")
	}
	if openCPUMigratable(`<domain><cpu mode="custom" migratable=" OFF " check="partial"/></domain>`) != nil {
		t.Fatal("padded off was marked")
	}
	if openCPUMigratable("<not") != nil {
		t.Fatal("invalid XML was marked")
	}
	if openCPUMigratable("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersOpenCPUMigratable(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"OpenCPUMigratable": &cpuMigratableNotice{Migratable: "on"},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "opencpumigratable", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"CPU 没有关闭迁移检查", "on", "migratable", "off", "不改 CPU", "data-tip", "特性检查", "host-passthrough"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "opencpumigratable", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已把 migratable 写成 off") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
