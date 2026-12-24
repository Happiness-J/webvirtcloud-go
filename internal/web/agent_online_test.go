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
	freeze := body[strings.Index(body, `value="guest-fsfreeze"`):]
	freeze = freeze[:strings.Index(freeze, "</form>")]
	if !strings.Contains(freeze, `name="confirm" value="yes"`) {
		t.Fatal("filesystem freeze form does not submit the required confirmation")
	}
	thaw := body[strings.Index(body, `value="guest-fsthaw"`):]
	thaw = thaw[:strings.Index(thaw, "</form>")]
	if strings.Contains(thaw, `name="confirm"`) {
		t.Fatal("filesystem thaw is not destructive and must not require confirmation")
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
	if strings.Contains(body, `value="guest-fsfreeze"`) || strings.Contains(body, `value="guest-fsthaw"`) {
		t.Fatal("offline guest still offered filesystem freeze")
	}
	if !strings.Contains(body, "当前不会排队") {
		t.Fatal("offline guest did not explain that freeze stays unqueued")
	}
}

func TestVMDetailShowsGuestDiagnosticsToViewer(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "viewer"}, Data: map[string]any{
		"Host": store.Host{ID: "host", Name: "compute"}, "VM": "web", "Video": videoDevice{}, "MaxMemoryBytes": uint64(1024), "Balloon": balloonView{GuestUsed: "未报告"},
		"Detail": libvirt.DomainDetail{
			GuestAgent:  "error: Guest agent is not responding: QEMU guest agent is not connected",
			MemoryStats: "当前分配: 128.0 MiB\n最近更新时间: 客户机尚未上报\n宿主机 RSS: 45.2 MiB",
			Domain:      libvirt.Domain{Name: "web", State: "running"},
			Info:        map[string]string{},
		},
		"GuestHostname":    "guest agent 未返回信息。请安装并启动 QEMU Guest Agent，或挂载工具 ISO。",
		"GuestOS":          "guest agent 未返回信息。请安装并启动 QEMU Guest Agent，或挂载工具 ISO。",
		"GuestFilesystems": "guest agent 未返回信息。请安装并启动 QEMU Guest Agent，或挂载工具 ISO。",
		"Boot":             bootInventory{Firmware: "UEFI", SecureBoot: "已启用", TPM: "未配置", BootOrder: "硬盘", BootMenu: "关闭"},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"客户机尚未上报", "QEMU guest agent is not connected", "尚未获得客户机 IP", "guest agent 未返回信息"} {
		if !strings.Contains(body, want) {
			t.Fatalf("viewer detail missing %q", want)
		}
	}
	if strings.Contains(body, "1970-01-01") || strings.Contains(body, `value="guest-fsfreeze"`) || strings.Contains(body, `value="guest-fsthaw"`) {
		t.Fatal("viewer detail exposed an epoch timestamp or a filesystem freeze control")
	}
}
