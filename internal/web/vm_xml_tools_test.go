package web

import (
	"os"
	"strings"
	"testing"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

func TestVMXMLToolsStayReadOnly(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "admin"}, Data: map[string]any{
		"Host": store.Host{ID: "host", Name: "compute"}, "VM": "guest", "Video": videoDevice{}, "MaxMemoryBytes": uint64(1024), "Balloon": balloonView{},
		"Detail": libvirt.DomainDetail{XML: "<domain name=\"guest\"><devices><disk/></devices></domain>", Domain: libvirt.Domain{Name: "guest", State: "shut off"}, Info: map[string]string{}},
		"Boot":   bootInventory{Firmware: "BIOS", SecureBoot: "未配置", TPM: "未配置", BootOrder: "硬盘", BootMenu: "关闭"},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{`id="vm-xml-source"`, `data-copy-target="vm-xml-source"`, "data-xml-find", "在虚拟机 XML 中查找", "不会修改虚拟机"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s", want)
		}
	}
	script, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"[data-xml-find]", "xml-hit", "没有匹配", "scrollIntoView"} {
		if !strings.Contains(string(script), want) {
			t.Fatalf("script missing %s", want)
		}
	}
	style, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(style), ".output.xml { max-height: 700px; overflow: auto; }") {
		t.Fatal("xml output is not scrollable")
	}
}
