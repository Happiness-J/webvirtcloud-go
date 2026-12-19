package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidBootloaderArgs(t *testing.T) {
	if invalidBootloaderArgs(`<domain><bootloader_args>--append=root=/dev/xvda</bootloader_args></domain>`) {
		t.Fatal("non-empty bootloader args are usable")
	}
	if invalidBootloaderArgs(`<domain><bootloader_args> --append=root=/dev/xvda </bootloader_args></domain>`) {
		t.Fatal("padded non-empty bootloader args are usable")
	}
	if !invalidBootloaderArgs(`<domain><bootloader_args></bootloader_args></domain>`) {
		t.Fatal("empty bootloader args are not usable")
	}
	if !invalidBootloaderArgs(`<domain><bootloader_args>   </bootloader_args></domain>`) {
		t.Fatal("blank bootloader args are not usable")
	}
	if invalidBootloaderArgs(`<domain><os><type arch="x86_64">hvm</type></os></domain>`) {
		t.Fatal("omitted bootloader args are not marked")
	}
	if invalidBootloaderArgs(`<domain><bootloader></bootloader></domain>`) {
		t.Fatal("an unusable bootloader is not the bootloader args")
	}
	if invalidBootloaderArgs(`<domain><bootloader>/usr/bin/pygrub</bootloader><bootloader_args>--append=root=/dev/xvda</bootloader_args></domain>`) {
		t.Fatal("usable bootloader args are not the bootloader")
	}
	if invalidBootloaderArgs(`<domain><os><bootloader_args></bootloader_args></os></domain>`) {
		t.Fatal("nested bootloader args are not the bootloader args")
	}
	if invalidBootloaderArgs(`<domain><devices><disk device="disk"><source file="/var/lib/libvirt/images/demo.qcow2"/><bootloader_args></bootloader_args></disk></devices></domain>`) {
		t.Fatal("bootloader args outside domain are not marked")
	}
	if !invalidBootloaderArgs(`<domain><bootloader_args>--append=root=/dev/xvda</bootloader_args><bootloader_args></bootloader_args></domain>`) {
		t.Fatal("one empty bootloader args among usable args was missed")
	}
	if invalidBootloaderArgs(`<domain></domain>`) {
		t.Fatal("domain without bootloader args is not marked")
	}
	if invalidBootloaderArgs(`<domain><bootloader_args>--append=root=/dev/xvda</domain>`) {
		t.Fatal("unreadable domain XML is not marked")
	}
	if invalidBootloaderArgs("  ") {
		t.Fatal("blank domain XML is not marked")
	}
}

func TestVMDetailRendersInvalidBootloaderArgs(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidBootloaderArgs": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidbootloaderargs", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明引导加载器参数", "domain", "bootloader_args", "非空字符串", "不显示参数", "不改引导加载器", "data-tip", "没有写明引导加载器"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "pygrub") || strings.Contains(body, "--append") || strings.Contains(body, "/dev/xvda") {
		t.Fatal("notice showed bootloader args as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidbootloaderargs", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已有引导加载器参数") && strings.Contains(rendered.String(), "但仍没有可用引导加载器参数") {
		t.Fatal("clear state used the warning")
	}
	if !strings.Contains(rendered.String(), "没有 bootloader_args 元素，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state missing", rendered.String())
	}
}
