package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutStorageSlice(t *testing.T) {
	if disksWithoutStorageSlice(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("no disks")
	}
	if disksWithoutStorageSlice(`<domain><devices><disk device="disk"><source file="/images/web.qcow2"></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("omitted slice")
	}
	if disksWithoutStorageSlice(`<domain><devices><disk device="disk"><source file="/images/web.qcow2" index="0"></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("source index is not a slice")
	}
	if disksWithoutStorageSlice(`<domain><devices><disk device="cdrom"><source file="/images/boot.iso"><slices><slice type="storage" offset="" size=""></slice></slices></source><target dev="sda"></target></disk></devices></domain>`) != nil {
		t.Fatal("optical disk")
	}
	got := disksWithoutStorageSlice(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"><slices><slice type="storage" offset="" size="512"></slice></slices></source><target dev="vda"></target></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" {
		t.Fatalf("empty offset: %+v", got)
	}
	blank := disksWithoutStorageSlice(`<domain><devices><disk device="lun"><source dev="/dev/vdb"><slices><slice type="storage" offset="  " size="512"></slice></slices></source><target dev="vdb"></target></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "vdb" || blank[0].Source != "/dev/vdb" {
		t.Fatalf("blank offset: %+v", blank)
	}
	other := disksWithoutStorageSlice(`<domain><devices><disk device="floppy"><source name="pool/vol"><slices><slice type="storage" offset="first" size="512"></slice></slices></source><target dev="fda"></target></disk></devices></domain>`)
	if len(other) != 1 || other[0].Target != "fda" || other[0].Source != "pool/vol" {
		t.Fatalf("other offset: %+v", other)
	}
	negative := disksWithoutStorageSlice(`<domain><devices><disk device="disk"><source file="/images/data.qcow2"><slices><slice type="storage" offset="-1" size="512"></slice></slices></source><target dev="vdc"></target></disk></devices></domain>`)
	if len(negative) != 1 || negative[0].Target != "vdc" {
		t.Fatalf("negative offset: %+v", negative)
	}
	zeroSize := disksWithoutStorageSlice(`<domain><devices><disk device="disk"><source file="/images/data.qcow2"><slices><slice type="storage" offset="0" size="0"></slice></slices></source><target dev="vdd"></target></disk></devices></domain>`)
	if len(zeroSize) != 1 || zeroSize[0].Target != "vdd" {
		t.Fatalf("zero size: %+v", zeroSize)
	}
	missingSize := disksWithoutStorageSlice(`<domain><devices><disk><source file="/images/data.qcow2"><slices><slice type="storage" offset="0"></slice></slices></source><target dev="vde"></target></disk></devices></domain>`)
	if len(missingSize) != 1 || missingSize[0].Target != "vde" {
		t.Fatalf("missing size: %+v", missingSize)
	}
	nested := disksWithoutStorageSlice(`<domain><devices><disk device="disk"><source file="/images/data.qcow2"><auth><slices><slice type="storage" offset="" size=""></slice></slices></auth></source><target dev="vda"></target></disk></devices></domain>`)
	if nested != nil {
		t.Fatalf("nested: %+v", nested)
	}
	outside := disksWithoutStorageSlice(`<domain><disk device="disk"><source file="/images/data.qcow2"><slices><slice type="storage" offset="" size=""></slice></slices></source><target dev="vda"></target></disk><devices></devices></domain>`)
	if outside != nil {
		t.Fatalf("outside devices: %+v", outside)
	}
	otherDevice := disksWithoutStorageSlice(`<domain><devices><controller><source><slices><slice type="storage" offset="" size=""></slice></slices></source></controller><disk device="disk"><source file="/images/ok.qcow2"><slices><slice type="storage" offset="0" size="512"></slice></slices></source><target dev="vda"></target></disk></devices></domain>`)
	if otherDevice != nil {
		t.Fatalf("other device: %+v", otherDevice)
	}
	network := disksWithoutStorageSlice(`<domain><devices><disk device="disk"><source file="/images/ok.qcow2"><slices><slice type="network" offset="" size=""></slice></slices></source><target dev="vda"></target></disk></devices></domain>`)
	if network != nil {
		t.Fatalf("non-storage type: %+v", network)
	}
	for _, value := range []string{`offset="0" size="1"`, `offset=" 16 " size=" 512 "`} {
		if disksWithoutStorageSlice(`<domain><devices><disk device="disk"><source file="/images/ok.qcow2"><slices><slice type="storage" `+value+`></slice></slices></source><target dev="vda"></target></disk></devices></domain>`) != nil {
			t.Fatalf("known %s", value)
		}
	}
	mixed := disksWithoutStorageSlice(`<domain><devices><disk device="disk"><source file="/images/ok.qcow2" index="1"><slices><slice type="storage" offset="0" size="512"></slice></slices></source><target dev="vda"></target></disk><disk device="cdrom"><source file="/images/boot.iso"><slices><slice type="storage" offset="" size=""></slice></slices></source><target dev="sda"></target></disk><disk device="disk"><source file="/images/data.qcow2"><slices><slice type="storage" offset="0" size="two"></slice></slices></source><target dev="vdb"></target></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "vdb" || mixed[0].Source != "/images/data.qcow2" {
		t.Fatalf("mixed: %+v", mixed)
	}
	if disksWithoutStorageSlice("<not") != nil {
		t.Fatal("broken xml")
	}
	if disksWithoutStorageSlice("  ") != nil {
		t.Fatal("blank definition")
	}
}

func TestVMDetailRendersMissingDiskStorageSlice(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskStorageSlices": []missingDiskStorageSlice{{Target: "vda", Source: "/images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskstorageslice", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘存储切片", "storage", "不显示偏移和大小", "不改磁盘", "data-tip", "没有写明磁盘来源索引", "vda", "/images/web.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "offset=") || strings.Contains(body, "size=") {
		t.Fatal("notice showed slice bounds")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskstorageslice", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些数据盘已填写 type 为 storage") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 storage slice，没有数据盘，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
