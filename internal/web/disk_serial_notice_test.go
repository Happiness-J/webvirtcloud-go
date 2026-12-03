package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutSerial(t *testing.T) {
	if disksWithoutSerial(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without disks was marked")
	}
	if disksWithoutSerial(`<domain><devices><disk type="file" device="cdrom"><target dev="sda"/></disk></devices></domain>`) != nil {
		t.Fatal("optical drive was marked")
	}
	got := disksWithoutSerial(`<domain><devices><disk type="file" device="disk"><source file="/var/lib/libvirt/images/a.qcow2"/><target dev="vda" bus="virtio" rotation_rate="1"/><blockio logical_block_size="512" physical_block_size="4096"/></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "/var/lib/libvirt/images/a.qcow2" {
		t.Fatalf("sector sizes without serial: %+v", got)
	}
	blank := disksWithoutSerial(`<domain><devices><disk type="file" device="disk"><target dev="vdb"/><serial>  </serial></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "vdb" {
		t.Fatalf("blank serial: %+v", blank)
	}
	mixed := disksWithoutSerial(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><serial>DISK-A</serial></disk><disk type="block" device="disk"><source dev="/dev/sdb"/><target dev="vdb"/></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "vdb" || mixed[0].Source != "/dev/sdb" {
		t.Fatalf("mixed disks: %+v", mixed)
	}
	if disksWithoutSerial(`<domain><devices><disk type="file" device="disk"><target dev="vda"/><serial>DISK-A</serial></disk></devices></domain>`) != nil {
		t.Fatal("filled serial was marked")
	}
	if disksWithoutSerial("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if disksWithoutSerial("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskSerial(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskSerials": []missingDiskSerial{{Target: "vda", Source: "/var/lib/libvirt/images/a.qcow2"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskserial", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘序列号", "serial", "不改磁盘", "data-tip", "磁盘没有写明逻辑扇区", "磁盘没有写明物理块大小", "vda"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskserial", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些磁盘没有填写") {
		t.Fatal("empty data rendered the missing notice")
	}
}
