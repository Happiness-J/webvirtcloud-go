package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingDiskDeviceReadBytes(t *testing.T) {
	if !missingDiskDeviceReadBytes(`<domain><devices><disk type="file" device="disk"><source file="/var/lib/libvirt/images/a.qcow2"/><target dev="vda"/><iotune><read_bytes_sec>1048576</read_bytes_sec></iotune></disk></devices></domain>`) {
		t.Fatal("iotune read bytes without a device limit was not marked")
	}
	if !missingDiskDeviceReadBytes(`<domain><devices><disk type="file" device="disk"><source file="/var/lib/libvirt/images/a.qcow2"/><target dev="vda"/></disk></devices><blkiotune><device><path>/var/lib/libvirt/images/a.qcow2</path><read_iops_sec>1000</read_iops_sec></device></blkiotune></domain>`) {
		t.Fatal("device read iops without read bytes was not marked")
	}
	if !missingDiskDeviceReadBytes(`<domain><devices><disk type="block" device="disk"><source dev="/dev/sdb"/><target dev="vdb"/></disk></devices><blkiotune><device><path>/dev/sda</path><read_bytes_sec>1048576</read_bytes_sec></device></blkiotune></domain>`) {
		t.Fatal("limit for a different path was not marked")
	}
	if !missingDiskDeviceReadBytes(`<domain><devices><disk type="file" device="disk"><source file="/var/lib/libvirt/images/a.qcow2"/><target dev="vda"/></disk></devices><blkiotune><device><path>/var/lib/libvirt/images/a.qcow2</path><read_bytes_sec>  </read_bytes_sec></device></blkiotune></domain>`) {
		t.Fatal("blank device read bytes was not marked")
	}
	if !missingDiskDeviceReadBytes(`<domain><devices><disk type="file" device="disk"><source file="/var/lib/libvirt/images/a.qcow2"/><target dev="vda"/></disk><disk type="file" device="disk"><source file="/var/lib/libvirt/images/b.qcow2"/><target dev="vdb"/></disk></devices><blkiotune><device><path>/var/lib/libvirt/images/a.qcow2</path><read_bytes_sec>1048576</read_bytes_sec></device></blkiotune></domain>`) {
		t.Fatal("one of two disks without a device read bytes limit was not marked")
	}
	if missingDiskDeviceReadBytes(`<domain><devices><disk type="file" device="disk"><source file="/var/lib/libvirt/images/a.qcow2"/><target dev="vda"/></disk></devices><blkiotune><device><path>/var/lib/libvirt/images/a.qcow2</path><read_bytes_sec>1048576</read_bytes_sec></device></blkiotune></domain>`) {
		t.Fatal("matching device read bytes was marked")
	}
	if missingDiskDeviceReadBytes(`<domain><devices><disk type="file" device="disk"><source file="/var/lib/libvirt/images/a.qcow2"/><target dev="vda"/><iotune><read_bytes_sec>1048576</read_bytes_sec></iotune></disk></devices><blkiotune><device><path>/var/lib/libvirt/images/a.qcow2</path><read_iops_sec>1000</read_iops_sec><read_bytes_sec>2097152</read_bytes_sec></device></blkiotune></domain>`) {
		t.Fatal("device read bytes beside iotune and read iops was marked")
	}
	if missingDiskDeviceReadBytes(`<domain><devices><disk type="file" device="cdrom"><source file="/var/lib/libvirt/images/boot.iso"/><target dev="sda"/></disk></devices></domain>`) {
		t.Fatal("optical drive was marked")
	}
	if missingDiskDeviceReadBytes(`<domain><devices><disk type="file" device="disk"><target dev="vda"/></disk></devices></domain>`) {
		t.Fatal("disk without a source path was marked")
	}
	if missingDiskDeviceReadBytes(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without disks was marked")
	}
	if missingDiskDeviceReadBytes("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if missingDiskDeviceReadBytes("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskDeviceReadBytes(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskDeviceReadBytes": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskdevicereadbytes", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明每块磁盘的读吞吐上限", "blkiotune", "device", "read_bytes_sec", "不改磁盘", "data-tip", "没有写明磁盘读吞吐上限", "没有写明每块磁盘的读 IOPS 上限"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskdevicereadbytes", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有磁盘") {
		t.Fatal("empty data rendered the missing notice")
	}
}
