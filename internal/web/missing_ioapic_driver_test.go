package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingIOAPICDriver(t *testing.T) {
	if !missingIOAPICDriver(`<domain><features><apic state="on"/><ioapic driver="qemu"/></features></domain>`) {
		t.Fatal("ioapic driver left qemu was not marked")
	}
	if !missingIOAPICDriver(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingIOAPICDriver(`<domain></domain>`) {
		t.Fatal("missing features were not marked")
	}
	if !missingIOAPICDriver(`<domain><features><acpi state="on"/><apic state="on"/><pae/><smm state="on"/></features></domain>`) {
		t.Fatal("apic without an ioapic driver was not marked")
	}
	if !missingIOAPICDriver(`<domain><features><apic state="off"/><ioapic driver=" QEMU "/></features></domain>`) {
		t.Fatal("padded ioapic driver qemu with apic off was not marked")
	}
	if !missingIOAPICDriver(`<domain><features><ioapic driver=""/></features></domain>`) {
		t.Fatal("blank ioapic driver was not marked")
	}
	if !missingIOAPICDriver(`<domain><features><ioapic/></features></domain>`) {
		t.Fatal("ioapic without a driver was not marked")
	}
	if missingIOAPICDriver(`<domain><features><acpi state="off"/><apic state="off"/><ioapic driver="kvm"/></features></domain>`) {
		t.Fatal("ioapic driver kvm was marked despite apic off")
	}
	if missingIOAPICDriver(`<domain><features><ioapic driver="KVM"/></features></domain>`) {
		t.Fatal("uppercase ioapic driver kvm was marked")
	}
	if missingIOAPICDriver(`<domain><features><ioapic driver=" kvm "/></features></domain>`) {
		t.Fatal("padded ioapic driver kvm was marked")
	}
	if missingIOAPICDriver("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if missingIOAPICDriver("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingIOAPICDriver(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingIOAPICDriver": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingioapicdriver", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 IO APIC 驱动", "ioapic driver", "kvm", "不改特性", "data-tip", "默认驱动", "没有打开 APIC"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingioapicdriver", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "IO APIC 驱动已写成 kvm") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
