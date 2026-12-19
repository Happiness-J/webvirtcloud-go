package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidDirectKernel(t *testing.T) {
	if invalidDirectKernel(`<domain><os><kernel>/var/lib/libvirt/boot/vmlinuz</kernel></os></domain>`) {
		t.Fatal("absolute path is a usable direct kernel")
	}
	if !invalidDirectKernel(`<domain><os><kernel> /var/lib/libvirt/boot/vmlinuz </kernel></os></domain>`) {
		t.Fatal("padded absolute path is not usable")
	}
	if !invalidDirectKernel(`<domain><os><kernel></kernel></os></domain>`) {
		t.Fatal("empty kernel is not usable")
	}
	if !invalidDirectKernel(`<domain><os><kernel>   </kernel></os></domain>`) {
		t.Fatal("blank kernel is not usable")
	}
	if !invalidDirectKernel(`<domain><os><kernel>vmlinuz</kernel></os></domain>`) {
		t.Fatal("relative path is not absolute")
	}
	if !invalidDirectKernel(`<domain><os><kernel>C:\boot\vmlinuz</kernel></os></domain>`) {
		t.Fatal("drive letter path is not an absolute path here")
	}
	if invalidDirectKernel(`<domain><os><type arch="x86_64">hvm</type></os></domain>`) {
		t.Fatal("omitted kernel is not marked")
	}
	if invalidDirectKernel(`<domain><os><acpi><table type="sdt"></table></acpi></os></domain>`) {
		t.Fatal("an unusable acpi table type is not the direct kernel")
	}
	if invalidDirectKernel(`<domain><os><kernel>/var/lib/libvirt/boot/vmlinuz</kernel><acpi><table type=""></table></acpi></os></domain>`) {
		t.Fatal("a usable kernel is not an acpi table type")
	}
	if invalidDirectKernel(`<domain><devices><disk device="disk"><source file="/var/lib/libvirt/images/demo.qcow2"/><kernel></kernel></disk></devices></domain>`) {
		t.Fatal("a kernel outside os is not marked")
	}
	if invalidDirectKernel(`<domain><os><bootloader><kernel></kernel></bootloader></os></domain>`) {
		t.Fatal("a nested kernel is not the direct kernel")
	}
	if !invalidDirectKernel(`<domain><os><kernel>/var/lib/libvirt/boot/vmlinuz</kernel><kernel></kernel></os></domain>`) {
		t.Fatal("one unusable kernel among usable kernels was missed")
	}
	if invalidDirectKernel(`<domain></domain>`) {
		t.Fatal("domain without a kernel is not marked")
	}
	if invalidDirectKernel(`<domain><os><kernel>/var/lib/libvirt/boot/vmlinuz</os>`) {
		t.Fatal("unreadable definition is not marked")
	}
	if invalidDirectKernel("  ") {
		t.Fatal("blank definition is not marked")
	}
}

func TestVMDetailRendersInvalidDirectKernel(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidDirectKernel": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invaliddirectkernel", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直接内核", "os", "kernel", "绝对路径", "不显示路径", "不改内核", "data-tip", "没有写明 ACPI 表类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "/var/lib/libvirt") || strings.Contains(body, ">vmlinuz<") {
		t.Fatal("notice showed a kernel path as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invaliddirectkernel", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已有 kernel") && strings.Contains(rendered.String(), "但仍没有可用直接内核") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有 kernel 元素，或这台虚拟机的定义读不到。") {
		t.Fatal("empty data omitted the quiet state")
	}
}
