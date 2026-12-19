package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidBootloader(t *testing.T) {
	if invalidBootloader(`<domain><bootloader>/usr/bin/pygrub</bootloader></domain>`) {
		t.Fatal("non-empty bootloader is usable")
	}
	if invalidBootloader(`<domain><bootloader> /usr/bin/pygrub </bootloader></domain>`) {
		t.Fatal("padded non-empty bootloader is usable")
	}
	if !invalidBootloader(`<domain><bootloader></bootloader></domain>`) {
		t.Fatal("empty bootloader is not usable")
	}
	if !invalidBootloader(`<domain><bootloader>   </bootloader></domain>`) {
		t.Fatal("blank bootloader is not usable")
	}
	if invalidBootloader(`<domain><os><type arch="x86_64">hvm</type></os></domain>`) {
		t.Fatal("omitted bootloader is not marked")
	}
	if invalidBootloader(`<domain><os><shim></shim></os></domain>`) {
		t.Fatal("an unusable shim is not the bootloader")
	}
	if invalidBootloader(`<domain><bootloader>/usr/bin/pygrub</bootloader><os><shim></shim></os></domain>`) {
		t.Fatal("a usable bootloader is not the shim")
	}
	if invalidBootloader(`<domain><os><bootloader></bootloader></os></domain>`) {
		t.Fatal("a nested bootloader is not the bootloader")
	}
	if invalidBootloader(`<domain><devices><disk device="disk"><source file="/var/lib/libvirt/images/demo.qcow2"/><bootloader></bootloader></disk></devices></domain>`) {
		t.Fatal("a bootloader outside domain is not marked")
	}
	if !invalidBootloader(`<domain><bootloader>/usr/bin/pygrub</bootloader><bootloader></bootloader></domain>`) {
		t.Fatal("one empty bootloader among usable bootloaders was missed")
	}
	if invalidBootloader(`<domain></domain>`) {
		t.Fatal("domain without a bootloader is not marked")
	}
	if invalidBootloader(`<domain><bootloader>/usr/bin/pygrub</domain>`) {
		t.Fatal("unreadable definition is not marked")
	}
	if invalidBootloader("  ") {
		t.Fatal("blank definition is not marked")
	}
}

func TestVMDetailRendersInvalidBootloader(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidBootloader": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidbootloader", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明引导加载器", "domain", "bootloader", "非空字符串", "不显示路径", "不改引导加载器", "data-tip", "没有写明 shim"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "pygrub") || strings.Contains(body, "/usr/bin") {
		t.Fatal("notice showed bootloader path as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidbootloader", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已有引导加载器") && strings.Contains(rendered.String(), "但仍没有可用引导加载器") {
		t.Fatal("clear state used the warning")
	}
	if !strings.Contains(rendered.String(), "没有 bootloader 元素，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state missing", rendered.String())
	}
}
