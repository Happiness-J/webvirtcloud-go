package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutVendor(t *testing.T) {
	if disksWithoutVendor(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without disks was marked")
	}
	if disksWithoutVendor(`<domain><devices><disk type="file" device="cdrom"><target dev="sda"/></disk></devices></domain>`) != nil {
		t.Fatal("optical drive was marked")
	}
	got := disksWithoutVendor(`<domain><devices><disk type="file" device="disk"><source file="/var/lib/libvirt/images/a.qcow2"/><target dev="vda"/><serial>DISK-A</serial></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" {
		t.Fatalf("serial without vendor: %+v", got)
	}
	blank := disksWithoutVendor(`<domain><devices><disk type="file" device="disk"><target dev="vdb"/><vendor>  </vendor></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "vdb" {
		t.Fatalf("blank vendor: %+v", blank)
	}
	if disksWithoutVendor(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><vendor>QEMU</vendor></disk></devices></domain>`) != nil {
		t.Fatal("filled vendor was marked")
	}
	if disksWithoutVendor("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if disksWithoutVendor("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskVendor(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskVendors": []missingDiskVendor{{Target: "vda", Source: "/var/lib/libvirt/images/a.qcow2"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskvendor", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘厂商标识", "vendor", "不改磁盘", "data-tip", "没有写明磁盘序列号", "vda"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskvendor", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些磁盘没有填写") {
		t.Fatal("empty data rendered the missing notice")
	}
}
