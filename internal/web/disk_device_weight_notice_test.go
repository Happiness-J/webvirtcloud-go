package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingDiskDeviceWeight(t *testing.T) {
	if !missingDiskDeviceWeight(`<domain><devices><disk type="file" device="disk"><source file="/var/lib/libvirt/images/a.qcow2"/><target dev="vda"/></disk></devices></domain>`) {
		t.Fatal("data disk without blkiotune was not marked")
	}
	if !missingDiskDeviceWeight(`<domain><devices><disk type="file" device="disk"><source file="/var/lib/libvirt/images/a.qcow2"/><target dev="vda"/></disk></devices><blkiotune><weight>500</weight></blkiotune></domain>`) {
		t.Fatal("domain weight without a device weight was not marked")
	}
	if !missingDiskDeviceWeight(`<domain><devices><disk type="block" device="disk"><source dev="/dev/sdb"/><target dev="vdb"/></disk></devices><blkiotune><device><path>/dev/sda</path><weight>300</weight></device></blkiotune></domain>`) {
		t.Fatal("weight for a different path was not marked")
	}
	if !missingDiskDeviceWeight(`<domain><devices><disk type="file" device="disk"><source file="/var/lib/libvirt/images/a.qcow2"/><target dev="vda"/></disk></devices><blkiotune><device><path>/var/lib/libvirt/images/a.qcow2</path><read_iops_sec>1000</read_iops_sec></device></blkiotune></domain>`) {
		t.Fatal("device entry without weight was not marked")
	}
	if !missingDiskDeviceWeight(`<domain><devices><disk type="file" device="disk"><source file="/var/lib/libvirt/images/a.qcow2"/><target dev="vda"/></disk><disk type="file" device="disk"><source file="/var/lib/libvirt/images/b.qcow2"/><target dev="vdb"/></disk></devices><blkiotune><device><path>/var/lib/libvirt/images/a.qcow2</path><weight>300</weight></device></blkiotune></domain>`) {
		t.Fatal("one of two disks without a device weight was not marked")
	}
	if missingDiskDeviceWeight(`<domain><devices><disk type="file" device="disk"><source file="/var/lib/libvirt/images/a.qcow2"/><target dev="vda"/></disk></devices><blkiotune><device><path>/var/lib/libvirt/images/a.qcow2</path><weight>300</weight></device></blkiotune></domain>`) {
		t.Fatal("matching device weight was marked")
	}
	if missingDiskDeviceWeight(`<domain><devices><disk type="file" device="disk"><source file="/var/lib/libvirt/images/a.qcow2"/><target dev="vda"/></disk></devices><blkiotune><weight>500</weight><device><path>/var/lib/libvirt/images/a.qcow2</path><weight>300</weight></device></blkiotune></domain>`) {
		t.Fatal("device weight beside the domain weight was marked")
	}
	if missingDiskDeviceWeight(`<domain><devices><disk type="file" device="cdrom"><source file="/var/lib/libvirt/images/boot.iso"/><target dev="sda"/></disk></devices></domain>`) {
		t.Fatal("optical drive was marked")
	}
	if missingDiskDeviceWeight(`<domain><devices><disk type="file" device="disk"><target dev="vda"/></disk></devices></domain>`) {
		t.Fatal("disk without a source path was marked")
	}
	if missingDiskDeviceWeight(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without disks was marked")
	}
	if missingDiskDeviceWeight("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingDiskDeviceWeight("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskDeviceWeight(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskDeviceWeight": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskdeviceweight", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明每块磁盘的 IO 权重", "blkiotune", "device", "默认权重", "不改磁盘", "data-tip", "没有写明磁盘 IO 权重"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskdeviceweight", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有磁盘") {
		t.Fatal("empty data rendered the missing notice")
	}
}
