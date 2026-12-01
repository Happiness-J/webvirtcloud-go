package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingHyperVVendorID(t *testing.T) {
	if !missingHyperVVendorID(`<domain><features><acpi state="on"/><apic state="on"/><hyperv><relaxed state="on"/><vapic state="on"/><synic state="on"/><frequencies state="on"/></hyperv></features></domain>`) {
		t.Fatal("hyperv without vendor_id was not marked")
	}
	if !missingHyperVVendorID(`<domain><features></features></domain>`) {
		t.Fatal("empty features were not marked")
	}
	if !missingHyperVVendorID(`<domain></domain>`) {
		t.Fatal("a definition without features was not marked")
	}
	if !missingHyperVVendorID(`<domain><features><hyperv></hyperv></features></domain>`) {
		t.Fatal("hyperv without vendor_id was not marked")
	}
	if !missingHyperVVendorID(`<domain><features><hyperv><vendor_id/></hyperv></features></domain>`) {
		t.Fatal("vendor_id without a value was not marked")
	}
	if !missingHyperVVendorID(`<domain><features><hyperv><vendor_id value=""/></hyperv></features></domain>`) {
		t.Fatal("empty vendor_id value was not marked")
	}
	if !missingHyperVVendorID(`<domain><features><hyperv><vendor_id value="   "/></hyperv></features></domain>`) {
		t.Fatal("whitespace vendor_id value was not marked")
	}
	if !missingHyperVVendorID(`<domain><features><hyperv><vendor_id state="on"/></hyperv></features></domain>`) {
		t.Fatal("vendor_id without a value attribute was not marked")
	}
	if missingHyperVVendorID(`<domain><features><apic state="off"/><hyperv><vendor_id value="KVM Hv"/><relaxed state="off"/><vapic state="off"/><spinlocks state="off"/><synic state="off"/><stimer state="off"/><vpindex state="off"/><tlbflush state="off"/><ipi state="off"/><frequencies state="off"/></hyperv></features><clock><timer name="hypervclock" present="no"/></clock><cpu mode="host-model" check="partial" migratable="on"><feature policy="disable" name="hypervisor"/></cpu></domain>`) {
		t.Fatal("a filled vendor_id was marked despite other hyperv features and cpu mode")
	}
	if missingHyperVVendorID(`<domain><features><hyperv><vendor_id value=" GenuineIntel "/></hyperv></features></domain>`) {
		t.Fatal("a padded vendor_id value was marked")
	}
	if missingHyperVVendorID("<not") {
		t.Fatal("invalid XML was marked")
	}
	if missingHyperVVendorID("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingHyperVVendorID(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHyperVVendorID": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervvendorid", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 Hyper-V 厂商号", "vendor_id", "不改厂商号", "data-tip", "默认厂商号", "放松计时"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghypervvendorid", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "Hyper-V 厂商号已填写") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
