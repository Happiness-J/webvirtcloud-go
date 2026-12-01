package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestOpenCPUCheck(t *testing.T) {
	blank := openCPUCheck(`<domain></domain>`)
	if blank == nil || blank.Check != "未填写" {
		t.Fatalf("missing cpu: %#v", blank)
	}
	empty := openCPUCheck(`<domain><cpu mode="host-passthrough"/></domain>`)
	if empty == nil || empty.Check != "未填写" {
		t.Fatalf("missing check: %#v", empty)
	}
	partial := openCPUCheck(`<domain><cpu mode="host-model" check="partial"/></domain>`)
	if partial == nil || partial.Check != "partial" {
		t.Fatalf("partial: %#v", partial)
	}
	full := openCPUCheck(`<domain><cpu mode="custom" check=" FULL "><model>Skylake-Client</model></cpu></domain>`)
	if full == nil || full.Check != "full" {
		t.Fatalf("padded full: %#v", full)
	}
	if openCPUCheck(`<domain><cpu mode="host-model" check="none"/></domain>`) != nil {
		t.Fatal("check none was marked")
	}
	if openCPUCheck(`<domain><cpu mode="custom" check=" NONE "/></domain>`) != nil {
		t.Fatal("padded none was marked")
	}
	if openCPUCheck("<not") != nil {
		t.Fatal("invalid XML was marked")
	}
	if openCPUCheck("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersOpenCPUCheck(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"OpenCPUCheck": &cpuCheckNotice{Check: "partial"},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "opencpucheck", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"CPU 没有关闭特性检查", "partial", "check", "none", "不改 CPU", "data-tip", "host-passthrough"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "opencpucheck", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已把 check 写成 none") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
