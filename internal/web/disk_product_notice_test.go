package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutProduct(t *testing.T) {
	if disksWithoutProduct(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without disks was marked")
	}
	if disksWithoutProduct(`<domain><devices><disk type="file" device="cdrom"><target dev="sda"/></disk></devices></domain>`) != nil {
		t.Fatal("optical drive was marked")
	}
	got := disksWithoutProduct(`<domain><devices><disk type="file" device="disk"><source file="/var/lib/libvirt/images/a.qcow2"/><target dev="vda"/><vendor>QEMU</vendor><serial>DISK-A</serial></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" {
		t.Fatalf("vendor and serial without product: %+v", got)
	}
	blank := disksWithoutProduct(`<domain><devices><disk type="file" device="disk"><target dev="vdb"/><product>  </product></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "vdb" {
		t.Fatalf("blank product: %+v", blank)
	}
	if disksWithoutProduct(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><product>QEMU HARDDISK</product></disk></devices></domain>`) != nil {
		t.Fatal("filled product was marked")
	}
	if disksWithoutProduct("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if disksWithoutProduct("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskProduct(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskProducts": []missingDiskProduct{{Target: "vda", Source: "/var/lib/libvirt/images/a.qcow2"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskproduct", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘产品名", "product", "不改磁盘", "data-tip", "没有写明磁盘厂商标识", "没有写明磁盘序列号", "vda"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskproduct", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些磁盘没有填写") {
		t.Fatal("empty data rendered the missing notice")
	}
}
