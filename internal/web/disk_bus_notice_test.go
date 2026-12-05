package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutBus(t *testing.T) {
	if disksWithoutBus(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without disks was marked")
	}
	if disksWithoutBus(`<domain><devices><disk type="file" device="cdrom"><target dev="sda"/></disk></devices></domain>`) != nil {
		t.Fatal("optical drive was marked")
	}
	got := disksWithoutBus(`<domain><devices><disk type="file" device="disk"><source file="/var/lib/libvirt/images/a.qcow2"/><target dev="vda"/><serial>DISK-A</serial><product>QEMU HARDDISK</product></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" {
		t.Fatalf("serial and product without bus: %+v", got)
	}
	unknown := disksWithoutBus(`<domain><devices><disk type="file" device="disk"><target dev="vdb" bus="other"/></disk></devices></domain>`)
	if len(unknown) != 1 || unknown[0].Target != "vdb" {
		t.Fatalf("unknown bus: %+v", unknown)
	}
	for _, bus := range []string{"virtio", "scsi", "sata", "nvme"} {
		if disksWithoutBus(`<domain><devices><disk type="file" device="disk"><target dev="vda" bus="`+bus+`"/></disk></devices></domain>`) != nil {
			t.Fatalf("%s was marked", bus)
		}
	}
	if disksWithoutBus("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if disksWithoutBus("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskBus(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskBuses": []missingDiskBus{{Target: "vda", Source: "/var/lib/libvirt/images/a.qcow2"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskbus", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘总线", "target", "bus", "不改磁盘", "data-tip", "磁盘总线不是 virtio", "vda"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskbus", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些磁盘没有填写") {
		t.Fatal("empty data rendered the missing notice")
	}
}
