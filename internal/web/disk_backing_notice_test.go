package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithBackingStore(t *testing.T) {
	if disksWithBackingStore(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a disk was marked")
	}
	chain := disksWithBackingStore(`<domain><devices><disk type="file" device="disk"><source file="/images/top.qcow2"></source><target dev="vda" bus="virtio"></target><backingStore type="file"><format type="qcow2"></format><source file="/images/base.qcow2"></source></backingStore></disk></devices></domain>`)
	if len(chain) != 1 || chain[0].Target != "vda" || chain[0].Source != "/images/top.qcow2" || chain[0].Backing != "/images/base.qcow2" {
		t.Fatal("data disk with a backing image was not marked")
	}
	dev := disksWithBackingStore(`<domain><devices><disk device="lun"><source dev="/dev/top"></source><target dev="sda"></target><backingStore><source dev="/dev/base"></source></backingStore></disk></devices></domain>`)
	if len(dev) != 1 || dev[0].Source != "/dev/top" || dev[0].Backing != "/dev/base" {
		t.Fatal("block backing image was not marked")
	}
	named := disksWithBackingStore(`<domain><devices><disk device="floppy"><source name="pool/top"></source><target dev="fda"></target><backingStore><format type="raw"></format></backingStore></disk></devices></domain>`)
	if len(named) != 1 || named[0].Source != "pool/top" || named[0].Backing != "raw" {
		t.Fatal("backing format without a source was not marked")
	}
	if disksWithBackingStore(`<domain><devices><disk device="disk"><source file="/images/plain.qcow2"></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("disk without a backing store was marked")
	}
	if disksWithBackingStore(`<domain><devices><disk device="disk"><target dev="vdb"></target><backingStore></backingStore></disk></devices></domain>`) != nil {
		t.Fatal("empty backing store was marked")
	}
	if disksWithBackingStore(`<domain><devices><disk device="cdrom"><target dev="sda"></target><backingStore><source file="/images/base.iso"></source></backingStore></disk></devices></domain>`) != nil {
		t.Fatal("optical disk was marked")
	}
	mixed := disksWithBackingStore(`<domain><devices><disk device="disk"><target dev="vda"></target></disk><disk device="disk"><source file="/images/top.qcow2"></source><target dev="vdb"></target><backingStore><source name="pool/base"></source></backingStore></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "vdb" || mixed[0].Backing != "pool/base" {
		t.Fatal("one backing chain among plain disks was not marked")
	}
	if disksWithBackingStore("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if disksWithBackingStore("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersDiskBackingChain(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"DiskBackingChains": []diskBackingChain{{Target: "vda", Source: "/images/top.qcow2", Backing: "/images/base.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "diskbackingchain", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘镜像链", "backingStore", "不改磁盘", "data-tip", "没有写明磁盘格式", "vda", "/images/top.qcow2", "/images/base.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "diskbackingchain", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些数据盘填写了 backingStore") {
		t.Fatal("empty data rendered the backing notice")
	}
}
