package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingDiskDeviceReadIOPS(t *testing.T) {
	if !missingDiskDeviceReadIOPS(`<domain><devices><disk type="file" device="disk"><source file="/var/lib/libvirt/images/a.qcow2"/><target dev="vda"/><iotune><read_iops_sec>1000</read_iops_sec></iotune></disk></devices></domain>`) {
		t.Fatal("iotune read iops without a device limit was not marked")
	}
	if !missingDiskDeviceReadIOPS(`<domain><devices><disk type="file" device="disk"><source file="/var/lib/libvirt/images/a.qcow2"/><target dev="vda"/></disk></devices><blkiotune><device><path>/var/lib/libvirt/images/a.qcow2</path><weight>300</weight></device></blkiotune></domain>`) {
		t.Fatal("device weight without read iops was not marked")
	}
	if !missingDiskDeviceReadIOPS(`<domain><devices><disk type="block" device="disk"><source dev="/dev/sdb"/><target dev="vdb"/></disk></devices><blkiotune><device><path>/dev/sda</path><read_iops_sec>1000</read_iops_sec></device></blkiotune></domain>`) {
		t.Fatal("limit for a different path was not marked")
	}
	if !missingDiskDeviceReadIOPS(`<domain><devices><disk type="file" device="disk"><source file="/var/lib/libvirt/images/a.qcow2"/><target dev="vda"/></disk></devices><blkiotune><device><path>/var/lib/libvirt/images/a.qcow2</path><read_iops_sec>  </read_iops_sec></device></blkiotune></domain>`) {
		t.Fatal("blank device read iops was not marked")
	}
	if !missingDiskDeviceReadIOPS(`<domain><devices><disk type="file" device="disk"><source file="/var/lib/libvirt/images/a.qcow2"/><target dev="vda"/></disk><disk type="file" device="disk"><source file="/var/lib/libvirt/images/b.qcow2"/><target dev="vdb"/></disk></devices><blkiotune><device><path>/var/lib/libvirt/images/a.qcow2</path><read_iops_sec>1000</read_iops_sec></device></blkiotune></domain>`) {
		t.Fatal("one of two disks without a device read iops was not marked")
	}
	if missingDiskDeviceReadIOPS(`<domain><devices><disk type="file" device="disk"><source file="/var/lib/libvirt/images/a.qcow2"/><target dev="vda"/></disk></devices><blkiotune><device><path>/var/lib/libvirt/images/a.qcow2</path><read_iops_sec>1000</read_iops_sec></device></blkiotune></domain>`) {
		t.Fatal("matching device read iops was marked")
	}
	if missingDiskDeviceReadIOPS(`<domain><devices><disk type="file" device="disk"><source file="/var/lib/libvirt/images/a.qcow2"/><target dev="vda"/><iotune><read_iops_sec>500</read_iops_sec></iotune></disk></devices><blkiotune><device><path>/var/lib/libvirt/images/a.qcow2</path><weight>300</weight><read_iops_sec>1000</read_iops_sec></device></blkiotune></domain>`) {
		t.Fatal("device read iops beside iotune and weight was marked")
	}
	if missingDiskDeviceReadIOPS(`<domain><devices><disk type="file" device="cdrom"><source file="/var/lib/libvirt/images/boot.iso"/><target dev="sda"/></disk></devices></domain>`) {
		t.Fatal("optical drive was marked")
	}
	if missingDiskDeviceReadIOPS(`<domain><devices><disk type="file" device="disk"><target dev="vda"/></disk></devices></domain>`) {
		t.Fatal("disk without a source path was marked")
	}
	if missingDiskDeviceReadIOPS(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without disks was marked")
	}
	if missingDiskDeviceReadIOPS("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingDiskDeviceReadIOPS("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskDeviceReadIOPS(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskDeviceReadIOPS": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskdevicereadiops", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明每块磁盘的读 IOPS 上限", "blkiotune", "device", "read_iops_sec", "不改磁盘", "data-tip", "没有写明磁盘读 IOPS 上限", "没有写明每块磁盘的 IO 权重"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskdevicereadiops", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有磁盘") {
		t.Fatal("empty data rendered the missing notice")
	}
}
