package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutPhysicalBlock(t *testing.T) {
	if disksWithoutPhysicalBlock(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("empty devices")
	}
	if disksWithoutPhysicalBlock(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vda" bus="virtio"/><blockio physical_block_size="512"/></disk></devices></domain>`) != nil {
		t.Fatal("positive physical block")
	}
	if disksWithoutPhysicalBlock(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vda"/><blockio physical_block_size=" 4096 "/></disk></devices></domain>`) != nil {
		t.Fatal("trimmed positive physical block")
	}
	if disksWithoutPhysicalBlock(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vda"/><blockio logical_block_size="512"/></disk></devices></domain>`) != nil {
		t.Fatal("omitted physical block")
	}
	if disksWithoutPhysicalBlock(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("omitted blockio")
	}
	if disksWithoutPhysicalBlock(`<domain><devices><disk type="file" device="cdrom"><source file="/images/boot.iso"/><target dev="sda"/><blockio physical_block_size=""/></disk></devices></domain>`) != nil {
		t.Fatal("optical disk")
	}
	got := disksWithoutPhysicalBlock(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vda"/><blockio physical_block_size=""/></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" {
		t.Fatalf("empty size: %+v", got)
	}
	spaces := disksWithoutPhysicalBlock(`<domain><devices><disk type="block" device="lun"><source dev="/dev/disk/by-id/data"/><target dev="vdb"/><blockio physical_block_size="  "/></disk></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Target != "vdb" || spaces[0].Source != "/dev/disk/by-id/data" {
		t.Fatalf("blank size: %+v", spaces)
	}
	zero := disksWithoutPhysicalBlock(`<domain><devices><disk type="dir" device="disk"><source dir="/images/data"/><target dev="vdc"/><blockio physical_block_size="0" logical_block_size="512" discard_granularity="4096"/></disk></devices></domain>`)
	if len(zero) != 1 || zero[0].Source != "/images/data" {
		t.Fatalf("zero is not positive: %+v", zero)
	}
	negative := disksWithoutPhysicalBlock(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/web.qcow2"/><target dev="vdd"/><blockio physical_block_size="-1"/></disk></devices></domain>`)
	if len(negative) != 1 || negative[0].Source != "images/web.qcow2" {
		t.Fatalf("negative: %+v", negative)
	}
	word := disksWithoutPhysicalBlock(`<domain><devices><disk type="volume" device="disk"><source pool="pool" volume="vol"/><target dev="vde"/><blockio physical_block_size="default"/></disk></devices></domain>`)
	if len(word) != 1 || word[0].Target != "vde" || word[0].Source != "" {
		t.Fatalf("word: %+v", word)
	}
	untyped := disksWithoutPhysicalBlock(`<domain><devices><disk device="disk"><source file="/images/ok.qcow2"/><target dev="vda"/><blockio physical_block_size="512"/></disk></devices></domain>`)
	if untyped != nil {
		t.Fatal("omitted device kind is still a data disk when the size is usable")
	}
	blankDevice := disksWithoutPhysicalBlock(`<domain><devices><disk device=""><source file="/images/web.qcow2"/><blockio physical_block_size="no"/></disk></devices></domain>`)
	if len(blankDevice) != 1 || blankDevice[0].Target != "" || blankDevice[0].Source != "/images/web.qcow2" {
		t.Fatalf("blank device: %+v", blankDevice)
	}
	nested := disksWithoutPhysicalBlock(`<domain><devices><disk type="file" device="disk"><source file="/images/ok.qcow2"/><target dev="vda"/><blockio physical_block_size="512"><blockio physical_block_size=""></blockio></blockio></disk></devices></domain>`)
	if nested != nil {
		t.Fatal("nested blockio")
	}
	outside := disksWithoutPhysicalBlock(`<domain><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda"/><blockio physical_block_size=""/></disk><devices></devices></domain>`)
	if outside != nil {
		t.Fatal("disk outside devices")
	}
	other := disksWithoutPhysicalBlock(`<domain><devices><controller type="scsi"><blockio physical_block_size=""/></controller><disk type="file" device="disk"><source file="/images/ok.qcow2"/><target dev="vda"/><blockio physical_block_size="512"/></disk></devices></domain>`)
	if other != nil {
		t.Fatal("controller blockio")
	}
	backing := disksWithoutPhysicalBlock(`<domain><devices><disk type="file" device="disk"><source file="/images/ok.qcow2"/><backingStore><blockio physical_block_size=""/></backingStore><target dev="vda"/><blockio physical_block_size="512"/></disk></devices></domain>`)
	if backing != nil {
		t.Fatal("backing blockio")
	}
	laterValid := disksWithoutPhysicalBlock(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vdl"/><blockio physical_block_size=""/><blockio physical_block_size="512"/></disk></devices></domain>`)
	if len(laterValid) != 1 || laterValid[0].Target != "vdl" {
		t.Fatalf("an invalid size stays marked beside a later usable one: %+v", laterValid)
	}
	if disksWithoutPhysicalBlock("<not") != nil {
		t.Fatal("unreadable")
	}
	if disksWithoutPhysicalBlock("  ") != nil {
		t.Fatal("blank document")
	}
}

func TestVMDetailRendersMissingDiskPhysicalBlock(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskPhysicalBlocks": []missingDiskPhysicalBlock{{Target: "vda", Source: "/images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskphysicalblock", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘物理块大小", "physical_block_size", "不显示块大小", "不改磁盘", "data-tip", "磁盘没有写明物理块大小", "vda", "/images/web.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "physical_block_size=") || strings.Contains(body, ">512<") || strings.Contains(body, ">4096<") {
		t.Fatal("notice showed the size")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskphysicalblock", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些数据盘已填写 physical_block_size") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 physical_block_size，没有数据盘，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
