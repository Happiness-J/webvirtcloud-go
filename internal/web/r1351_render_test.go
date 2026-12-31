package web

import (
	"os"
	"strings"
	"testing"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

func TestR1351RenderDetailFixture(t *testing.T) {
	if os.Getenv("WVC_R1351_RENDER") == "" {
		t.Skip()
	}
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "web-01", Nav: "vms", CSRF: "csrf", User: &store.User{Username: "r1350admin", Role: "admin"}, Data: map[string]any{
		"Host": store.Host{ID: "host_r1350", Name: "隔离计算"}, "VM": "web-01",
		"Video": videoDevice{Model: "virtio", VRAM: 16}, "MaxMemoryBytes": uint64(1 << 30),
		"Balloon": balloonView{Current: "1 GiB", GuestUsed: "未报告", Reclaimed: "未报告"},
		"Detail":  libvirt.DomainDetail{Domain: libvirt.Domain{Name: "web-01", State: "shut off"}, Info: map[string]string{"vcpus": "2", "memory": "1024 MiB"}},
		"Boot":    bootInventory{Firmware: "BIOS", SecureBoot: "未启用", TPM: "未配置", BootOrder: "硬盘", BootMenu: "关闭"},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	body = strings.ReplaceAll(body, `href="/static/`, `href="http://127.0.0.1:18150/static/`)
	body = strings.ReplaceAll(body, `src="/static/`, `src="http://127.0.0.1:18150/static/`)
	if err := os.WriteFile("/tmp/wvc-r1351-detail.html", []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
