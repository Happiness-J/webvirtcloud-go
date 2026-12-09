package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutReadonly(t *testing.T) {
	if disksWithoutReadonly(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without disks was marked")
	}
	got := disksWithoutReadonly(`<domain><devices><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda" bus="virtio"/></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "/images/data.qcow2" {
		t.Fatalf("data disk without readonly: %+v", got)
	}
	if disksWithoutReadonly(`<domain><devices><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda"/><readonly/></disk></devices></domain>`) != nil {
		t.Fatal("readonly data disk was marked")
	}
	if disksWithoutReadonly(`<domain><devices><disk type="file" device="cdrom"><source file="/images/boot.iso"/><target dev="sda"/></disk></devices></domain>`) != nil {
		t.Fatal("optical disk was marked")
	}
	if disksWithoutReadonly(`<domain><devices><disk type="file" device="floppy"><target dev="fda"/></disk></devices></domain>`) != nil {
		t.Fatal("floppy was marked")
	}
	if disksWithoutReadonly(`<domain><devices><disk type="block"><source dev="/dev/sdb"/><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("disk without a device kind was marked")
	}
	block := disksWithoutReadonly(`<domain><devices><disk type="block" device="disk"><source dev="/dev/sdb"/><target dev="vdb"/></disk></devices></domain>`)
	if len(block) != 1 || block[0].Target != "vdb" || block[0].Source != "/dev/sdb" {
		t.Fatalf("block data disk: %+v", block)
	}
	mixed := disksWithoutReadonly(`<domain><devices><disk device="disk" type="file"><source file="/images/a.qcow2"/><target dev="vda"/><readonly/></disk><disk device="disk" type="network"><source name="pool/vol"/><target dev="vdb"/></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "vdb" || mixed[0].Source != "pool/vol" {
		t.Fatalf("one missing readonly among marked disks: %+v", mixed)
	}
	if disksWithoutReadonly("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if disksWithoutReadonly("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskReadonly(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskReadonly": []missingDiskReadonly{{Target: "vda", Source: "/images/data.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskreadonly", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘只读", "readonly", "不改磁盘", "data-tip", "没有写明磁盘设备种类", "数据盘仍是只读", "vda", "/images/data.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskreadonly", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些数据盘没有 readonly") {
		t.Fatal("empty data rendered the missing notice")
	}
}
