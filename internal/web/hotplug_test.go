package web

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"webvirtcloud-go/internal/libvirt"
)

func TestHotplugDiskAttachUsesFreeVirtioTarget(t *testing.T) {
	devices := []libvirt.BlockDevice{{Device: "disk", Target: "vda", Source: "/images/boot.qcow2"}}
	args, err := hotplugArgs("disk-attach", "web", "/images/data.qcow2", "", "", true, devices)
	if err != nil {
		t.Fatal(err)
	}
	if len(args) != 10 || args[2] != "/images/data.qcow2" || args[3] != "vdb" || args[5] != "virtio" || args[6] != "--subdriver" || args[7] != "qcow2" {
		t.Fatalf("args = %#v", args)
	}
	raw, err := hotplugArgs("disk-attach", "web", "/images/data.raw", "", "", true, devices)
	if err != nil || len(raw) != 10 || raw[7] != "raw" {
		t.Fatalf("raw args = %#v err=%v", raw, err)
	}
	if _, err = hotplugArgs("disk-attach", "web", "/images/data.iso", "", "", true, devices); err == nil {
		t.Fatal("iso accepted as a virtio disk")
	}
	if _, err = hotplugArgs("disk-attach", "web", "/images/../secret.qcow2", "", "", true, devices); err == nil {
		t.Fatal("path traversal accepted")
	}
	if _, err = hotplugArgs("disk-attach", "web", "/images/data.qcow2", "", "/images/data.qcow2", true, devices); err == nil {
		t.Fatal("source path accepted as a disk target")
	}
}

func TestHotplugCDROMRequiresExistingDrive(t *testing.T) {
	devices := []libvirt.BlockDevice{
		{Device: "disk", Target: "vda", Source: "/images/boot.qcow2"},
		{Device: "cdrom", Target: "sda", Source: "-"},
	}
	isoPath := filepath.Join(t.TempDir(), "tools.iso")
	body := make([]byte, 0x8006)
	copy(body[0x8001:], []byte("CD001"))
	if err := os.WriteFile(isoPath, body, 0o644); err != nil {
		t.Fatal(err)
	}
	args, err := hotplugArgs("cdrom-change", "web", isoPath, "", "sda", true, devices)
	if err != nil || len(args) < 5 || args[3] != "--insert" || args[4] != isoPath {
		t.Fatalf("insert args = %#v err=%v", args, err)
	}
	if _, err = hotplugArgs("cdrom-change", "web", "", "", "sda", true, devices); err == nil || !strings.Contains(err.Error(), "没有光盘可以弹出") {
		t.Fatalf("empty eject err = %v", err)
	}
	occupied := []libvirt.BlockDevice{{Device: "cdrom", Target: "sda", Source: "/iso/old.iso"}}
	eject, err := hotplugArgs("cdrom-change", "web", "", "", "sda", true, occupied)
	if err != nil || len(eject) < 4 || eject[3] != "--eject" {
		t.Fatalf("eject args = %#v err=%v", eject, err)
	}
	if _, err = hotplugArgs("cdrom-change", "web", "/images/tools.iso", "", "vda", true, devices); err == nil {
		t.Fatal("disk target accepted as a cdrom")
	}
	if _, err = hotplugArgs("cdrom-change", "web", "/images/tools.bin", "", "sda", true, devices); err == nil {
		t.Fatal("non-iso media accepted")
	}
	occupiedAgain := []libvirt.BlockDevice{{Device: "cdrom", Target: "sda", Source: "/iso/old.iso"}}
	if _, err = hotplugArgs("cdrom-change", "web", "/images/tools.iso", "", "sda", true, occupiedAgain); err == nil {
		t.Fatal("occupied cdrom accepted another insert")
	}
	blank := []libvirt.BlockDevice{{Device: "cdrom", Target: "sda", Source: "   "}}
	if _, err = hotplugArgs("cdrom-change", "web", "", "", "sda", false, blank); err == nil || !strings.Contains(err.Error(), "没有光盘可以弹出") {
		t.Fatalf("blank source eject err = %v", err)
	}
	other := []libvirt.BlockDevice{
		{Device: "cdrom", Target: "sdb", Source: "/iso/other.iso"},
		{Device: "cdrom", Target: "sda"},
	}
	if _, err = hotplugArgs("cdrom-change", "web", "", "", "sda", true, other); err == nil || !strings.Contains(err.Error(), "没有光盘可以弹出") {
		t.Fatalf("other drive media counted for empty target: %v", err)
	}
}

func TestHotplugCDROMRejectsAFileThatOnlyLooksLikeISO(t *testing.T) {
	dir := t.TempDir()
	fake := filepath.Join(dir, "notes.iso")
	if err := os.WriteFile(fake, []byte("this is not an optical image"), 0o644); err != nil {
		t.Fatal(err)
	}
	devices := []libvirt.BlockDevice{{Device: "cdrom", Target: "sda", Source: "-"}}
	if _, err := hotplugArgs("cdrom-change", "web", fake, "", "sda", false, devices); err == nil || !strings.Contains(err.Error(), "不是 ISO") {
		t.Fatalf("plain text iso err = %v", err)
	}
	real := filepath.Join(dir, "tools.iso")
	body := make([]byte, 0x8006)
	copy(body[0x8001:], []byte("CD001"))
	if err := os.WriteFile(real, body, 0o644); err != nil {
		t.Fatal(err)
	}
	args, err := hotplugArgs("cdrom-change", "web", real, "", "sda", false, devices)
	if err != nil || len(args) < 5 || args[4] != real {
		t.Fatalf("real iso args = %#v err=%v", args, err)
	}
}

func TestHotplugDiskDetachRejectsBootDisk(t *testing.T) {
	devices := []libvirt.BlockDevice{
		{Device: "disk", Target: "vda", Source: "/images/boot.qcow2"},
		{Device: "disk", Target: "vdb", Source: "/images/data.qcow2"},
	}
	args, err := hotplugArgs("disk-detach", "web", "", "", "vdb", true, devices)
	if err != nil || len(args) < 3 || args[2] != "vdb" {
		t.Fatalf("detach args = %#v err=%v", args, err)
	}
	if _, err = hotplugArgs("disk-detach", "web", "", "", "vda", true, devices); err == nil {
		t.Fatal("boot disk detach accepted")
	}
	if _, err = hotplugArgs("disk-detach", "web", "", "", "sda", true, devices); err == nil {
		t.Fatal("non-virtio detach accepted")
	}
}

func TestHotplugNICAttachAndDetach(t *testing.T) {
	attach, err := hotplugArgs("nic-attach", "web", "", "lab", "", true, nil)
	if err != nil || len(attach) != 8 || attach[2] != "network" || attach[3] != "lab" {
		t.Fatalf("attach = %#v err=%v", attach, err)
	}
	user, err := hotplugArgs("nic-attach", "web", "", "user", "", false, nil)
	if err != nil || len(user) != 4 || user[0] != "attach-device" || user[2] != "/dev/stdin" || user[3] != "--config" {
		t.Fatalf("user attach = %#v err=%v", user, err)
	}
	if _, err = hotplugArgs("nic-attach", "web", "", "user", "", true, nil); err == nil {
		t.Fatal("live user attach accepted")
	}
	xmlText, err := nicDeviceXML("network", "lab", "52:54:00:AA:BB:CC")
	if err != nil || xmlText != "<interface type='network'><source network='lab'/><mac address='52:54:00:aa:bb:cc'/><model type='virtio'/></interface>" {
		t.Fatalf("xml=%q err=%v", xmlText, err)
	}
	detach, err := hotplugArgs("nic-detach", "web", "", "network", "52:54:00:aa:bb:cc", true, nil)
	if err != nil || len(detach) != 7 || detach[2] != "network" || detach[4] != "52:54:00:aa:bb:cc" {
		t.Fatalf("detach = %#v err=%v", detach, err)
	}
	if _, err = hotplugArgs("nic-detach", "web", "", "network", "", true, nil); err == nil {
		t.Fatal("network detach without mac accepted")
	}
	if _, err = hotplugArgs("nic-detach", "web", "", "bridge", "52:54:00:aa:bb:cc", false, nil); err == nil {
		t.Fatal("bridge detach accepted")
	}
}

func TestUSBDiskSourceAndTarget(t *testing.T) {
	devices := []libvirt.BlockDevice{
		{Device: "disk", Target: "sda", Source: "/dev/disk/by-id/usb-boot"},
		{Device: "cdrom", Target: "sdb", Source: "/iso/tools.iso"},
	}
	if !diskSourceUsed(devices, "/dev/disk/by-id/usb-boot") {
		t.Fatal("existing usb source was treated as free")
	}
	if diskSourceUsed(devices, "/dev/disk/by-id/usb-data") {
		t.Fatal("unused source was treated as attached")
	}
	if diskSourceUsed(devices, "/iso/tools.iso") {
		t.Fatal("cdrom source counted as a usb disk")
	}
	target, err := nextDiskTarget(devices)
	if err != nil || target != "sdc" {
		t.Fatalf("target = %q err=%v", target, err)
	}
	if !diskTarget(devices, "SDA") {
		t.Fatal("existing sd target was not recognized")
	}
	if diskTarget(devices, "sdb") {
		t.Fatal("cdrom target counted as a usb disk")
	}
}
