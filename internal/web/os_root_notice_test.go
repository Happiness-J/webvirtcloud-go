package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidOSRoot(t *testing.T) {
	if invalidOSRoot(`<domain><os><root>/dev/vda1</root></os></domain>`) {
		t.Fatal("absolute path is usable")
	}
	if !invalidOSRoot(`<domain><os><root> /dev/vda1 </root></os></domain>`) {
		t.Fatal("padded absolute path is not usable")
	}
	if !invalidOSRoot(`<domain><os><root></root></os></domain>`) {
		t.Fatal("empty root is not usable")
	}
	if !invalidOSRoot(`<domain><os><root>   </root></os></domain>`) {
		t.Fatal("blank root is not usable")
	}
	if !invalidOSRoot(`<domain><os><root>vda1</root></os></domain>`) {
		t.Fatal("relative path is not absolute")
	}
	if !invalidOSRoot(`<domain><os><root>C:\dev\vda1</root></os></domain>`) {
		t.Fatal("drive letter path is not an absolute path here")
	}
	if invalidOSRoot(`<domain><os><type arch="x86_64">hvm</type></os></domain>`) {
		t.Fatal("omitted root is not marked")
	}
	if invalidOSRoot(`<domain><os><initrd></initrd></os></domain>`) {
		t.Fatal("an unusable initial ramdisk is not the root device")
	}
	if invalidOSRoot(`<domain><os><root>/dev/vda1</root><initrd></initrd></os></domain>`) {
		t.Fatal("a usable root device is not the initial ramdisk")
	}
	if invalidOSRoot(`<domain><devices><filesystem><source dir="/srv/share"/><target dir="share"/><root></root></filesystem></devices></domain>`) {
		t.Fatal("a root outside os is not marked")
	}
	if invalidOSRoot(`<domain><os><bootloader><root></root></bootloader></os></domain>`) {
		t.Fatal("a nested root is not the root device")
	}
	if !invalidOSRoot(`<domain><os><root>/dev/vda1</root><root></root></os></domain>`) {
		t.Fatal("one unusable root among usable roots was missed")
	}
	if invalidOSRoot(`<domain></domain>`) {
		t.Fatal("domain without a root is not marked")
	}
	if invalidOSRoot(`<domain><os><root>/dev/vda1</os>`) {
		t.Fatal("unreadable definition is not marked")
	}
	if invalidOSRoot("  ") {
		t.Fatal("blank definition is not marked")
	}
}

func TestVMDetailRendersInvalidOSRoot(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidOSRoot": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidosroot", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明根设备", "os", "root", "绝对路径", "不显示路径", "不改根设备", "data-tip", "没有写明初始内存盘"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "/dev/vda") || strings.Contains(body, ">vda1<") {
		t.Fatal("notice showed a root path as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidosroot", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已有 root") && strings.Contains(rendered.String(), "但仍没有可用根设备") {
		t.Fatal("clear state used the warning")
	}
	if !strings.Contains(rendered.String(), "没有 root 元素，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state missing", rendered.String())
	}
}
