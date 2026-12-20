package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidInitrd(t *testing.T) {
	if invalidInitrd(`<domain><os><initrd>/var/lib/libvirt/boot/guest.initrd</initrd></os></domain>`) {
		t.Fatal("absolute path is usable")
	}
	if !invalidInitrd(`<domain><os><initrd> /var/lib/libvirt/boot/guest.initrd </initrd></os></domain>`) {
		t.Fatal("padded absolute path is not usable")
	}
	if !invalidInitrd(`<domain><os><initrd></initrd></os></domain>`) {
		t.Fatal("empty initrd is not usable")
	}
	if !invalidInitrd(`<domain><os><initrd>   </initrd></os></domain>`) {
		t.Fatal("blank initrd is not usable")
	}
	if !invalidInitrd(`<domain><os><initrd>guest.initrd</initrd></os></domain>`) {
		t.Fatal("relative path is not absolute")
	}
	if !invalidInitrd(`<domain><os><initrd>C:\boot\guest.initrd</initrd></os></domain>`) {
		t.Fatal("drive letter path is not an absolute path here")
	}
	if invalidInitrd(`<domain><os><type arch="aarch64">hvm</type></os></domain>`) {
		t.Fatal("omitted initrd is not marked")
	}
	if invalidInitrd(`<domain><os><dtb></dtb></os></domain>`) {
		t.Fatal("an unusable device tree is not the initial ramdisk")
	}
	if invalidInitrd(`<domain><os><initrd>/var/lib/libvirt/boot/guest.initrd</initrd><dtb></dtb></os></domain>`) {
		t.Fatal("a usable initial ramdisk is not the device tree")
	}
	if invalidInitrd(`<domain><devices><disk device="disk"><source file="/var/lib/libvirt/images/demo.qcow2"/><initrd></initrd></disk></devices></domain>`) {
		t.Fatal("an initrd outside os is not marked")
	}
	if invalidInitrd(`<domain><os><bootloader><initrd></initrd></bootloader></os></domain>`) {
		t.Fatal("a nested initrd is not the initial ramdisk")
	}
	if !invalidInitrd(`<domain><os><initrd>/var/lib/libvirt/boot/guest.initrd</initrd><initrd></initrd></os></domain>`) {
		t.Fatal("one unusable initrd among usable initrds was missed")
	}
	if invalidInitrd(`<domain></domain>`) {
		t.Fatal("domain without an initrd is not marked")
	}
	if invalidInitrd(`<domain><os><initrd>/var/lib/libvirt/boot/guest.initrd</os>`) {
		t.Fatal("unreadable definition is not marked")
	}
	if invalidInitrd("  ") {
		t.Fatal("blank definition is not marked")
	}
}

func TestVMDetailRendersInvalidInitrd(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidInitrd": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidinitrd", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明初始内存盘", "os", "initrd", "绝对路径", "不显示路径", "不改初始内存盘", "data-tip", "没有写明设备树"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "/var/lib/libvirt") || strings.Contains(body, ">guest.initrd<") {
		t.Fatal("notice showed an initial ramdisk path as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidinitrd", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已有 initrd") && strings.Contains(rendered.String(), "但仍没有可用初始内存盘") {
		t.Fatal("clear state used the warning")
	}
	if !strings.Contains(rendered.String(), "没有 initrd 元素，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state missing", rendered.String())
	}
}
