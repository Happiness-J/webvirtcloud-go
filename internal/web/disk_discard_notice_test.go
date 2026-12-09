package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithInvalidDiscard(t *testing.T) {
	if disksWithInvalidDiscard(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without disks was marked")
	}
	if disksWithInvalidDiscard(`<domain><devices><disk type="file" device="disk"><driver name="qemu"/><source file="/images/data.qcow2"/><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("omitted discard was marked")
	}
	got := disksWithInvalidDiscard(`<domain><devices><disk type="file" device="disk"><driver name="qemu" discard=""/><source file="/images/data.qcow2"/><target dev="vda" bus="virtio"/></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "/images/data.qcow2" {
		t.Fatalf("empty discard: %+v", got)
	}
	blank := disksWithInvalidDiscard(`<domain><devices><disk type="block" device="disk"><driver discard="  "/><source dev="/dev/sdb"/><target dev="vdb"/></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "vdb" || blank[0].Source != "/dev/sdb" {
		t.Fatalf("blank discard: %+v", blank)
	}
	bad := disksWithInvalidDiscard(`<domain><devices><disk type="network" device="disk"><driver discard="off"/><source name="pool/vol"/><target dev="vdc"/></disk></devices></domain>`)
	if len(bad) != 1 || bad[0].Target != "vdc" || bad[0].Source != "pool/vol" {
		t.Fatalf("unknown discard: %+v", bad)
	}
	for _, mode := range []string{"unmap", "ignore", " Unmap "} {
		if disksWithInvalidDiscard(`<domain><devices><disk device="disk" type="file"><driver discard="`+mode+`"/><source file="/images/ok.qcow2"/><target dev="vda"/></disk></devices></domain>`) != nil {
			t.Fatalf("%s was marked", mode)
		}
	}
	if disksWithInvalidDiscard(`<domain><devices><disk device="cdrom" type="file"><driver discard=""/><source file="/images/boot.iso"/><target dev="sda"/></disk></devices></domain>`) != nil {
		t.Fatal("optical disk was marked")
	}
	if disksWithInvalidDiscard(`<domain><devices><disk type="file"><driver discard="other"/><source file="/images/data.qcow2"/><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("disk without a device kind was marked")
	}
	mixed := disksWithInvalidDiscard(`<domain><devices><disk device="disk" type="file"><driver discard="unmap"/><source file="/images/a.qcow2"/><target dev="vda"/></disk><disk device="disk" type="file"><driver name="qemu"/><source file="/images/b.qcow2"/><target dev="vdb"/></disk><disk device="disk" type="file"><driver discard="other"/><source file="/images/c.qcow2"/><target dev="vdc"/></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "vdc" || mixed[0].Source != "/images/c.qcow2" {
		t.Fatalf("one invalid discard among valid disks: %+v", mixed)
	}
	if disksWithInvalidDiscard("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if disksWithInvalidDiscard("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersInvalidDiskDiscard(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskDiscards": []missingDiskDiscard{{Target: "vda", Source: "/images/data.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskdiscard", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘丢弃", "discard", "不改磁盘", "data-tip", "没有写明磁盘驱动名称", "没有开启空间回收", "vda", "/images/data.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskdiscard", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些数据盘已填写 discard") {
		t.Fatal("empty data rendered the missing notice")
	}
}
