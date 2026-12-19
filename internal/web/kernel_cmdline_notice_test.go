package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidKernelCmdline(t *testing.T) {
	if invalidKernelCmdline(`<domain><os><cmdline>console=ttyS0</cmdline></os></domain>`) {
		t.Fatal("non-empty cmdline is usable kernel parameters")
	}
	if invalidKernelCmdline(`<domain><os><cmdline> console=ttyS0 root=/dev/vda1 </cmdline></os></domain>`) {
		t.Fatal("padded non-empty cmdline is usable")
	}
	if !invalidKernelCmdline(`<domain><os><cmdline></cmdline></os></domain>`) {
		t.Fatal("empty cmdline is not usable")
	}
	if !invalidKernelCmdline(`<domain><os><cmdline>   </cmdline></os></domain>`) {
		t.Fatal("blank cmdline is not usable")
	}
	if invalidKernelCmdline(`<domain><os><type arch="x86_64">hvm</type></os></domain>`) {
		t.Fatal("omitted cmdline is not marked")
	}
	if invalidKernelCmdline(`<domain><os><kernel></kernel></os></domain>`) {
		t.Fatal("an unusable direct kernel is not the kernel parameters")
	}
	if invalidKernelCmdline(`<domain><os><cmdline>console=ttyS0</cmdline><kernel></kernel></os></domain>`) {
		t.Fatal("usable kernel parameters are not a direct kernel")
	}
	if invalidKernelCmdline(`<domain><devices><disk device="disk"><source file="/var/lib/libvirt/images/demo.qcow2"/><cmdline></cmdline></disk></devices></domain>`) {
		t.Fatal("a cmdline outside os is not marked")
	}
	if invalidKernelCmdline(`<domain><os><bootloader><cmdline></cmdline></bootloader></os></domain>`) {
		t.Fatal("a nested cmdline is not the kernel parameters")
	}
	if !invalidKernelCmdline(`<domain><os><cmdline>console=ttyS0</cmdline><cmdline></cmdline></os></domain>`) {
		t.Fatal("one empty cmdline among usable cmdlines was missed")
	}
	if invalidKernelCmdline(`<domain></domain>`) {
		t.Fatal("domain without a cmdline is not marked")
	}
	if invalidKernelCmdline(`<domain><os><cmdline>console=ttyS0</os>`) {
		t.Fatal("unreadable definition is not marked")
	}
	if invalidKernelCmdline("  ") {
		t.Fatal("blank definition is not marked")
	}
}

func TestVMDetailRendersInvalidKernelCmdline(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidKernelCmdline": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidkernelcmdline", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内核参数", "os", "cmdline", "非空字符串", "不显示参数", "不改内核", "data-tip", "没有写明直接内核"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "console=ttyS0") || strings.Contains(body, "root=/dev") {
		t.Fatal("notice showed kernel parameters as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidkernelcmdline", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已有 cmdline") && strings.Contains(rendered.String(), "但仍没有可用内核参数") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有 cmdline 元素，或这台虚拟机的定义读不到。") {
		t.Fatal("empty data omitted the quiet state")
	}
}
