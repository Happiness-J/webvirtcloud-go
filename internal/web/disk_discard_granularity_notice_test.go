package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutDiscardGranularity(t *testing.T) {
	if disksWithoutDiscardGranularity(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("empty devices")
	}
	if disksWithoutDiscardGranularity(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vda" bus="virtio"/><blockio discard_granularity="512"/></disk></devices></domain>`) != nil {
		t.Fatal("positive discard granularity")
	}
	if disksWithoutDiscardGranularity(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vda"/><blockio discard_granularity=" 4096 "/></disk></devices></domain>`) != nil {
		t.Fatal("trimmed positive discard granularity")
	}
	if disksWithoutDiscardGranularity(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vda"/><blockio physical_block_size="512"/></disk></devices></domain>`) != nil {
		t.Fatal("omitted discard granularity")
	}
	if disksWithoutDiscardGranularity(`<domain><devices><disk type="file" device="disk"><driver discard="unmap"/><source file="/images/web.qcow2"/><target dev="vda"/><blockio discard_granularity="4096"/></disk></devices></domain>`) != nil {
		t.Fatal("discard policy is not the granularity")
	}
	if disksWithoutDiscardGranularity(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("omitted blockio")
	}
	if disksWithoutDiscardGranularity(`<domain><devices><disk type="file" device="cdrom"><source file="/images/boot.iso"/><target dev="sda"/><blockio discard_granularity=""/></disk></devices></domain>`) != nil {
		t.Fatal("optical disk")
	}
	got := disksWithoutDiscardGranularity(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vda"/><blockio discard_granularity=""/></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" {
		t.Fatalf("empty granularity: %+v", got)
	}
	spaces := disksWithoutDiscardGranularity(`<domain><devices><disk type="block" device="lun"><source dev="/dev/disk/by-id/data"/><target dev="vdb"/><blockio discard_granularity="  "/></disk></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Target != "vdb" || spaces[0].Source != "/dev/disk/by-id/data" {
		t.Fatalf("blank granularity: %+v", spaces)
	}
	zero := disksWithoutDiscardGranularity(`<domain><devices><disk type="dir" device="disk"><source dir="/images/data"/><target dev="vdc"/><blockio discard_granularity="0" physical_block_size="512" logical_block_size="4096"/></disk></devices></domain>`)
	if len(zero) != 1 || zero[0].Source != "/images/data" {
		t.Fatalf("zero is not positive: %+v", zero)
	}
	negative := disksWithoutDiscardGranularity(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/web.qcow2"/><target dev="vdd"/><blockio discard_granularity="-1"/></disk></devices></domain>`)
	if len(negative) != 1 || negative[0].Source != "images/web.qcow2" {
		t.Fatalf("negative: %+v", negative)
	}
	word := disksWithoutDiscardGranularity(`<domain><devices><disk type="volume" device="disk"><source pool="pool" volume="vol"/><target dev="vde"/><blockio discard_granularity="default"/></disk></devices></domain>`)
	if len(word) != 1 || word[0].Target != "vde" || word[0].Source != "" {
		t.Fatalf("word: %+v", word)
	}
	untyped := disksWithoutDiscardGranularity(`<domain><devices><disk device="disk"><source file="/images/ok.qcow2"/><target dev="vda"/><blockio discard_granularity="512"/></disk></devices></domain>`)
	if untyped != nil {
		t.Fatal("omitted device kind is still a data disk when the granularity is usable")
	}
	blankDevice := disksWithoutDiscardGranularity(`<domain><devices><disk device=""><source file="/images/web.qcow2"/><blockio discard_granularity="no"/></disk></devices></domain>`)
	if len(blankDevice) != 1 || blankDevice[0].Target != "" || blankDevice[0].Source != "/images/web.qcow2" {
		t.Fatalf("blank device: %+v", blankDevice)
	}
	nested := disksWithoutDiscardGranularity(`<domain><devices><disk type="file" device="disk"><source file="/images/ok.qcow2"/><target dev="vda"/><blockio discard_granularity="512"><blockio discard_granularity=""></blockio></blockio></disk></devices></domain>`)
	if nested != nil {
		t.Fatal("nested blockio")
	}
	outside := disksWithoutDiscardGranularity(`<domain><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda"/><blockio discard_granularity=""/></disk><devices></devices></domain>`)
	if outside != nil {
		t.Fatal("disk outside devices")
	}
	other := disksWithoutDiscardGranularity(`<domain><devices><controller type="scsi"><blockio discard_granularity=""/></controller><disk type="file" device="disk"><source file="/images/ok.qcow2"/><target dev="vda"/><blockio discard_granularity="512"/></disk></devices></domain>`)
	if other != nil {
		t.Fatal("controller blockio")
	}
	backing := disksWithoutDiscardGranularity(`<domain><devices><disk type="file" device="disk"><source file="/images/ok.qcow2"/><backingStore><blockio discard_granularity=""/></backingStore><target dev="vda"/><blockio discard_granularity="512"/></disk></devices></domain>`)
	if backing != nil {
		t.Fatal("backing blockio")
	}
	laterValid := disksWithoutDiscardGranularity(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vdl"/><blockio discard_granularity=""/><blockio discard_granularity="512"/></disk></devices></domain>`)
	if len(laterValid) != 1 || laterValid[0].Target != "vdl" {
		t.Fatalf("an invalid granularity stays marked beside a later usable one: %+v", laterValid)
	}
	if disksWithoutDiscardGranularity("<not") != nil {
		t.Fatal("unreadable")
	}
	if disksWithoutDiscardGranularity("  ") != nil {
		t.Fatal("blank document")
	}
}

func TestVMDetailRendersMissingDiskDiscardGranularity(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskDiscardGranularities": []missingDiskDiscardGranularity{{Target: "vda", Source: "/images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskdiscardgranularity", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘丢弃粒度", "discard_granularity", "不显示粒度", "不改磁盘", "data-tip", "磁盘没有写明丢弃粒度", "vda", "/images/web.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "discard_granularity=") || strings.Contains(body, ">512<") || strings.Contains(body, ">4096<") {
		t.Fatal("notice showed the granularity")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskdiscardgranularity", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些数据盘已填写 discard_granularity") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 discard_granularity，没有数据盘，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
