package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutTarget(t *testing.T) {
	if disksWithoutTarget(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a disk was marked")
	}
	missing := disksWithoutTarget(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"></source><target bus="virtio"></target></disk></devices></domain>`)
	if len(missing) != 1 || missing[0].Source != "/images/web.qcow2" || missing[0].Kind != "disk" {
		t.Fatal("disk without a target dev was not marked")
	}
	blank := disksWithoutTarget(`<domain><devices><disk device="cdrom"><source dev="/dev/sr0"></source><target dev="  " bus="sata"></target></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Source != "/dev/sr0" || blank[0].Kind != "cdrom" {
		t.Fatal("blank target dev was not marked")
	}
	named := disksWithoutTarget(`<domain><devices><disk device="disk"><source name="pool/vol"></source></disk></devices></domain>`)
	if len(named) != 1 || named[0].Source != "pool/vol" {
		t.Fatal("disk without a target element was not marked")
	}
	if disksWithoutTarget(`<domain><devices><disk device="lun"><target dev="sda" bus="scsi"></target></disk></devices></domain>`) != nil {
		t.Fatal("disk with a target dev was marked")
	}
	mixed := disksWithoutTarget(`<domain><devices><disk device="disk"><target dev="vda" bus="virtio"></target></disk><disk device="floppy"><source file="/images/boot.img"></source></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Source != "/images/boot.img" || mixed[0].Kind != "floppy" {
		t.Fatal("one unset target among named targets was not marked")
	}
	if disksWithoutTarget(`<domain><devices><disk><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("known target without a device kind was marked")
	}
	if disksWithoutTarget("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if disksWithoutTarget("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskTarget(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskTargets": []missingDiskTarget{{Source: "/images/web.qcow2", Kind: "disk"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisktarget", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘目标", "target dev", "不改磁盘", "data-tip", "没有写明磁盘总线", "没有写明磁盘设备种类", "/images/web.qcow2", "disk", "未写来源"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisktarget", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些磁盘没有填写 target dev") {
		t.Fatal("empty data rendered the missing notice")
	}
}
