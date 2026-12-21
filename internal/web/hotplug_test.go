package web

import (
	"testing"

	"webvirtcloud-go/internal/libvirt"
)

func TestHotplugDiskAttachUsesFreeVirtioTarget(t *testing.T) {
	devices := []libvirt.BlockDevice{{Device: "disk", Target: "vda", Source: "/images/boot.qcow2"}}
	args, err := hotplugArgs("disk-attach", "web", "/images/data.qcow2", "", "", devices)
	if err != nil {
		t.Fatal(err)
	}
	if len(args) != 8 || args[2] != "/images/data.qcow2" || args[3] != "vdb" || args[5] != "virtio" {
		t.Fatalf("args = %#v", args)
	}
	if _, err = hotplugArgs("disk-attach", "web", "/images/../secret.qcow2", "", "", devices); err == nil {
		t.Fatal("path traversal accepted")
	}
	if _, err = hotplugArgs("disk-attach", "web", "/images/data.qcow2", "", "/images/data.qcow2", devices); err == nil {
		t.Fatal("source path accepted as a disk target")
	}
}

func TestHotplugCDROMRequiresExistingDrive(t *testing.T) {
	devices := []libvirt.BlockDevice{
		{Device: "disk", Target: "vda", Source: "/images/boot.qcow2"},
		{Device: "cdrom", Target: "sda", Source: "-"},
	}
	args, err := hotplugArgs("cdrom-change", "web", "/images/tools.iso", "", "sda", devices)
	if err != nil || len(args) < 5 || args[3] != "--insert" || args[4] != "/images/tools.iso" {
		t.Fatalf("insert args = %#v err=%v", args, err)
	}
	eject, err := hotplugArgs("cdrom-change", "web", "", "", "sda", devices)
	if err != nil || len(eject) < 4 || eject[3] != "--eject" {
		t.Fatalf("eject args = %#v err=%v", eject, err)
	}
	if _, err = hotplugArgs("cdrom-change", "web", "/images/tools.iso", "", "vda", devices); err == nil {
		t.Fatal("disk target accepted as a cdrom")
	}
	if _, err = hotplugArgs("cdrom-change", "web", "/images/tools.bin", "", "sda", devices); err == nil {
		t.Fatal("non-iso media accepted")
	}
}

func TestHotplugDiskDetachRejectsBootDisk(t *testing.T) {
	devices := []libvirt.BlockDevice{
		{Device: "disk", Target: "vda", Source: "/images/boot.qcow2"},
		{Device: "disk", Target: "vdb", Source: "/images/data.qcow2"},
	}
	args, err := hotplugArgs("disk-detach", "web", "", "", "vdb", devices)
	if err != nil || len(args) < 3 || args[2] != "vdb" {
		t.Fatalf("detach args = %#v err=%v", args, err)
	}
	if _, err = hotplugArgs("disk-detach", "web", "", "", "vda", devices); err == nil {
		t.Fatal("boot disk detach accepted")
	}
	if _, err = hotplugArgs("disk-detach", "web", "", "", "sda", devices); err == nil {
		t.Fatal("non-virtio detach accepted")
	}
}
