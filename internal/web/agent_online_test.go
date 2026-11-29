package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

func TestVMDetailRendersAgentOnline(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Host": store.Host{ID: "host", Name: "compute"}, "VM": "web", "Video": videoDevice{}, "MaxMemoryBytes": uint64(1024), "Balloon": balloonView{},
		"Detail": libvirt.DomainDetail{AgentOnline: true, Domain: libvirt.Domain{Name: "web", State: "running"}, Info: map[string]string{}},
		"Boot":   bootInventory{Firmware: "UEFI", SecureBoot: "已启用", TPM: "未配置", BootOrder: "硬盘", BootMenu: "关闭"},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	online := strings.Index(body, `pill ok">代理在线`)
	if online < 0 || strings.Contains(body, `pill bad">代理离线`) {
		t.Fatal("online marker missing")
	}
	if !strings.Contains(body, "探活成功") {
		t.Fatal("tip missing")
	}

	page.Data.(map[string]any)["Detail"] = libvirt.DomainDetail{GuestAgent: "guest agent is not responding", Domain: libvirt.Domain{Name: "web", State: "shutoff"}, Info: map[string]string{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body = rendered.String()
	if !strings.Contains(body, `pill bad">代理离线`) || strings.Contains(body, `pill ok">代理在线`) {
		t.Fatal("offline marker missing")
	}
}
