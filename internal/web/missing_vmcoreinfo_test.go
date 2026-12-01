package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingVMCoreInfo(t *testing.T) {
	if !missingVMCoreInfo(`<domain><features><acpi state="on"/><apic state="on"/><vmcoreinfo state="off"/></features></domain>`) {
		t.Fatal("vmcoreinfo left off was not marked")
	}
	if !missingVMCoreInfo(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingVMCoreInfo(`<domain></domain>`) {
		t.Fatal("missing features were not marked")
	}
	if !missingVMCoreInfo(`<domain><features><acpi/><apic/><pae/><smm state="on"/><vmport state="off"/></features></domain>`) {
		t.Fatal("acpi apic pae smm and vmport without vmcoreinfo were not marked")
	}
	if !missingVMCoreInfo(`<domain><features><vmcoreinfo state=" OFF "/></features><devices><panic model="isa"/></devices></domain>`) {
		t.Fatal("padded vmcoreinfo off with a panic device was not marked")
	}
	if !missingVMCoreInfo(`<domain><features><vmcoreinfo state="yes"/></features></domain>`) {
		t.Fatal("vmcoreinfo written as yes was not marked")
	}
	if missingVMCoreInfo(`<domain><features><acpi state="off"/><apic state="off"/><pae state="off"/><smm state="off"/><vmport state="on"/><vmcoreinfo state="on"/></features></domain>`) {
		t.Fatal("vmcoreinfo on was marked despite acpi apic pae smm and vmport")
	}
	if missingVMCoreInfo(`<domain><features><vmcoreinfo state="ON"/></features></domain>`) {
		t.Fatal("uppercase vmcoreinfo on was marked")
	}
	if missingVMCoreInfo(`<domain><features><vmcoreinfo state=" on "/></features></domain>`) {
		t.Fatal("padded vmcoreinfo on was marked")
	}
	if missingVMCoreInfo("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if missingVMCoreInfo("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingVMCoreInfo(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVMCoreInfo": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvmcoreinfo", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开崩溃信息", "vmcoreinfo", "on", "不改特性", "data-tip", "内存布局", "panic 设备"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvmcoreinfo", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "崩溃信息已打开") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
