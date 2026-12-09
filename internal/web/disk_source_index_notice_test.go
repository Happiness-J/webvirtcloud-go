package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutSourceIndex(t *testing.T) {
	if disksWithoutSourceIndex(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a disk was marked")
	}
	blank := disksWithoutSourceIndex(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2" index=""></source><target dev="vda" bus="virtio"></target></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "vda" || blank[0].Source != "/images/web.qcow2" {
		t.Fatal("blank source index was not marked")
	}
	space := disksWithoutSourceIndex(`<domain><devices><disk device="lun"><source dev="/dev/vdb" index="  "></source><target dev="vdb"></target></disk></devices></domain>`)
	if len(space) != 1 || space[0].Target != "vdb" || space[0].Source != "/dev/vdb" {
		t.Fatal("whitespace source index was not marked")
	}
	other := disksWithoutSourceIndex(`<domain><devices><disk device="floppy"><source name="pool/vol" index="first"></source><target dev="fda"></target></disk></devices></domain>`)
	if len(other) != 1 || other[0].Target != "fda" || other[0].Source != "pool/vol" {
		t.Fatal("non-numeric source index was not marked")
	}
	negative := disksWithoutSourceIndex(`<domain><devices><disk device="disk"><source file="/images/data.qcow2" index="-1"></source><target dev="vdc"></target></disk></devices></domain>`)
	if len(negative) != 1 || negative[0].Target != "vdc" {
		t.Fatal("negative source index was not marked")
	}
	if disksWithoutSourceIndex(`<domain><devices><disk device="disk"><source file="/images/web.qcow2"></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("omitted source index was marked")
	}
	if disksWithoutSourceIndex(`<domain><devices><disk device="disk"><source file="/images/web.qcow2" index="0"></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("zero source index was marked")
	}
	if disksWithoutSourceIndex(`<domain><devices><disk device="disk"><source file="/images/web.qcow2" index="2"></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("positive source index was marked")
	}
	if disksWithoutSourceIndex(`<domain><devices><disk device="cdrom"><source file="/images/boot.iso" index=""></source><target dev="sda"></target></disk></devices></domain>`) != nil {
		t.Fatal("optical disk was marked")
	}
	mixed := disksWithoutSourceIndex(`<domain><devices><disk device="disk"><source file="/images/ok.qcow2" index="1"></source><target dev="vda"></target></disk><disk device="disk"><source file="/images/bad.qcow2" index="two"></source><target dev="vdb"></target></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "vdb" || mixed[0].Source != "/images/bad.qcow2" {
		t.Fatal("one invalid index among valid indexes was not marked")
	}
	if disksWithoutSourceIndex("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if disksWithoutSourceIndex("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskSourceIndex(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskSourceIndexes": []missingDiskSourceIndex{{Target: "vda", Source: "/images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisksourceindex", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘来源索引", "source index", "不改磁盘", "data-tip", "没有写明磁盘目标", "省略", "vda", "/images/web.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisksourceindex", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些数据盘的 source index") {
		t.Fatal("empty data rendered the missing notice")
	}
}
