package web

import (
	"strings"
	"testing"
	"time"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

func TestVMStateLabelNamesPausedSeparately(t *testing.T) {
	if got := vmStateLabel("paused"); got != "已挂起" {
		t.Fatalf("paused = %q", got)
	}
	if got := vmStateLabel("running"); got != "运行中" {
		t.Fatalf("running = %q", got)
	}
	if got := vmStateLabel("  "); got != "未知" {
		t.Fatalf("blank = %q", got)
	}
	if got := vmStateLabel("blocked"); got != "blocked" {
		t.Fatalf("unknown state = %q", got)
	}
	if got := vmStateLabel("shutdown"); got != "正在关机" || got == vmStateLabel("shut off") {
		t.Fatalf("in-progress shutdown = %q", got)
	}
}

func TestVMDetailExplainsStuckPowerDelete(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	for _, state := range []string{"blocked", "shutdown", "pmsuspended"} {
		page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "admin"}, Data: map[string]any{
			"Host": store.Host{ID: "host", Name: "compute", Enabled: true, CreatedAt: time.Unix(1, 0)},
			"VM":   "web", "Video": videoDevice{}, "MaxMemoryBytes": uint64(1024), "Balloon": balloonView{},
			"Actions": vmActions("admin", state, "disable"),
			"Detail":  libvirt.DomainDetail{Domain: libvirt.Domain{Name: "web", State: state}, Info: map[string]string{}},
		}}
		var rendered strings.Builder
		if err := templates["vm_detail"].ExecuteTemplate(&rendered, "base", page); err != nil {
			t.Fatal(err)
		}
		body := rendered.String()
		if !strings.Contains(body, ">强制断电<") || !strings.Contains(body, "正常关机无法结束这个状态") {
			t.Fatalf("stuck delete hint missing for %s", state)
		}
		if strings.Contains(body, "请先正常关机") {
			t.Fatalf("stuck state %s still asks for ACPI shutdown", state)
		}
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "admin"}, Data: map[string]any{
		"Host": store.Host{ID: "host", Name: "compute", Enabled: true, CreatedAt: time.Unix(1, 0)},
		"VM":   "web", "Video": videoDevice{}, "MaxMemoryBytes": uint64(1024), "Balloon": balloonView{},
		"Actions": vmActions("admin", "running", "disable"),
		"Detail":  libvirt.DomainDetail{Domain: libvirt.Domain{Name: "web", State: "running"}, Info: map[string]string{}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "请先正常关机") {
		t.Fatal("running VM no longer explains that delete waits for shutdown")
	}
}
