package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutDeviceKind(t *testing.T) {
	if disksWithoutDeviceKind(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a disk was marked")
	}
	missing := disksWithoutDeviceKind(`<domain><devices><disk type="file"><source file="/images/web.qcow2"></source><target dev="vda" bus="virtio"></target></disk></devices></domain>`)
	if len(missing) != 1 || missing[0].Target != "vda" || missing[0].Source != "/images/web.qcow2" {
		t.Fatal("disk without a device kind was not marked")
	}
	blank := disksWithoutDeviceKind(`<domain><devices><disk device="  "><target dev="vdb" bus="scsi"></target></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "vdb" {
		t.Fatal("blank device kind was not marked")
	}
	unknown := disksWithoutDeviceKind(`<domain><devices><disk device="other"><source dev="/dev/sdb"></source><target bus="sata"></target></disk></devices></domain>`)
	if len(unknown) != 1 || unknown[0].Source != "/dev/sdb" || unknown[0].Target != "" {
		t.Fatal("unknown device kind was not marked")
	}
	for _, kind := range []string{"disk", "cdrom", "floppy", "lun"} {
		if disksWithoutDeviceKind(`<domain><devices><disk device="`+kind+`"><target dev="vda" bus="virtio"></target></disk></devices></domain>`) != nil {
			t.Fatalf("%s was marked", kind)
		}
	}
	mixed := disksWithoutDeviceKind(`<domain><devices><disk device="disk"><target dev="vda" bus="virtio"></target></disk><disk><source name="pool/vol"></source><target dev="vdb"></target></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "vdb" || mixed[0].Source != "pool/vol" {
		t.Fatal("one unset kind among known kinds was not marked")
	}
	if disksWithoutDeviceKind(`<domain><devices><disk device="cdrom"></disk></devices></domain>`) != nil {
		t.Fatal("known kind without a bus was marked")
	}
	if disksWithoutDeviceKind("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if disksWithoutDeviceKind("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskKind(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskKinds": []missingDiskKind{{Target: "vda", Source: "/images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskkind", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘设备种类", "device", "cdrom", "floppy", "lun", "不改磁盘", "data-tip", "没有写明磁盘总线", "vda", "/images/web.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskkind", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些磁盘没有把 device") {
		t.Fatal("empty data rendered the missing notice")
	}
}
