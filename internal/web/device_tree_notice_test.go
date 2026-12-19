package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidDeviceTree(t *testing.T) {
	if invalidDeviceTree(`<domain><os><dtb>/var/lib/libvirt/boot/guest.dtb</dtb></os></domain>`) {
		t.Fatal("absolute path is a usable device tree")
	}
	if !invalidDeviceTree(`<domain><os><dtb> /var/lib/libvirt/boot/guest.dtb </dtb></os></domain>`) {
		t.Fatal("padded absolute path is not usable")
	}
	if !invalidDeviceTree(`<domain><os><dtb></dtb></os></domain>`) {
		t.Fatal("empty dtb is not usable")
	}
	if !invalidDeviceTree(`<domain><os><dtb>   </dtb></os></domain>`) {
		t.Fatal("blank dtb is not usable")
	}
	if !invalidDeviceTree(`<domain><os><dtb>guest.dtb</dtb></os></domain>`) {
		t.Fatal("relative path is not absolute")
	}
	if !invalidDeviceTree(`<domain><os><dtb>C:\boot\guest.dtb</dtb></os></domain>`) {
		t.Fatal("drive letter path is not an absolute path here")
	}
	if invalidDeviceTree(`<domain><os><type arch="aarch64">hvm</type></os></domain>`) {
		t.Fatal("omitted dtb is not marked")
	}
	if invalidDeviceTree(`<domain><os><cmdline></cmdline></os></domain>`) {
		t.Fatal("unusable kernel parameters are not the device tree")
	}
	if invalidDeviceTree(`<domain><os><dtb>/var/lib/libvirt/boot/guest.dtb</dtb><cmdline></cmdline></os></domain>`) {
		t.Fatal("a usable device tree is not kernel parameters")
	}
	if invalidDeviceTree(`<domain><devices><disk device="disk"><source file="/var/lib/libvirt/images/demo.qcow2"/><dtb></dtb></disk></devices></domain>`) {
		t.Fatal("a dtb outside os is not marked")
	}
	if invalidDeviceTree(`<domain><os><bootloader><dtb></dtb></bootloader></os></domain>`) {
		t.Fatal("a nested dtb is not the device tree")
	}
	if !invalidDeviceTree(`<domain><os><dtb>/var/lib/libvirt/boot/guest.dtb</dtb><dtb></dtb></os></domain>`) {
		t.Fatal("one unusable dtb among usable dtbs was missed")
	}
	if invalidDeviceTree(`<domain></domain>`) {
		t.Fatal("domain without a dtb is not marked")
	}
	if invalidDeviceTree(`<domain><os><dtb>/var/lib/libvirt/boot/guest.dtb</os>`) {
		t.Fatal("unreadable definition is not marked")
	}
	if invalidDeviceTree("  ") {
		t.Fatal("blank definition is not marked")
	}
}

func TestVMDetailRendersInvalidDeviceTree(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidDeviceTree": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invaliddevicetree", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明设备树", "os", "dtb", "绝对路径", "不显示路径", "不改设备树", "data-tip", "没有写明内核参数"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "/var/lib/libvirt") || strings.Contains(body, ">guest.dtb<") {
		t.Fatal("notice showed a device tree path as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invaliddevicetree", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已有 dtb") && strings.Contains(rendered.String(), "但仍没有可用设备树") {
		t.Fatal("clear state used the warning")
	}
	if !strings.Contains(rendered.String(), "没有 dtb 元素，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state missing", rendered.String())
	}
}
