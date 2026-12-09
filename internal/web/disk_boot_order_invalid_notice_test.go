package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithInvalidBootOrder(t *testing.T) {
	if disksWithInvalidBootOrder(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without disks was marked")
	}
	if disksWithInvalidBootOrder(`<domain><devices><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("omitted boot element was marked")
	}
	got := disksWithInvalidBootOrder(`<domain><devices><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda" bus="virtio"/><boot order=""/></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "/images/data.qcow2" {
		t.Fatalf("empty order: %+v", got)
	}
	blank := disksWithInvalidBootOrder(`<domain><devices><disk type="block" device="disk"><source dev="/dev/sdb"/><target dev="vdb"/><boot order="  "/></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "vdb" || blank[0].Source != "/dev/sdb" {
		t.Fatalf("blank order: %+v", blank)
	}
	bad := disksWithInvalidBootOrder(`<domain><devices><disk type="network" device="disk"><source name="pool/vol"/><target dev="vdc"/><boot order="first"/></disk></devices></domain>`)
	if len(bad) != 1 || bad[0].Target != "vdc" || bad[0].Source != "pool/vol" {
		t.Fatalf("non-numeric order: %+v", bad)
	}
	if disksWithInvalidBootOrder(`<domain><devices><disk device="disk" type="file"><source file="/images/ok.qcow2"/><target dev="vda"/><boot order="1"/></disk></devices></domain>`) != nil {
		t.Fatal("numeric order was marked")
	}
	if disksWithInvalidBootOrder(`<domain><devices><disk device="disk" type="file"><source file="/images/ok.qcow2"/><target dev="vda"/><boot order=" 2 "/></disk></devices></domain>`) != nil {
		t.Fatal("padded numeric order was marked")
	}
	if disksWithInvalidBootOrder(`<domain><devices><disk device="cdrom" type="file"><source file="/images/boot.iso"/><target dev="sda"/><boot order=""/></disk></devices></domain>`) != nil {
		t.Fatal("optical disk was marked")
	}
	if disksWithInvalidBootOrder(`<domain><devices><disk type="file"><source file="/images/data.qcow2"/><target dev="vda"/><boot order=""/></disk></devices></domain>`) != nil {
		t.Fatal("disk without a device kind was marked")
	}
	mixed := disksWithInvalidBootOrder(`<domain><devices><disk device="disk" type="file"><source file="/images/a.qcow2"/><target dev="vda"/><boot order="1"/></disk><disk device="disk" type="file"><source file="/images/b.qcow2"/><target dev="vdb"/></disk><disk device="disk" type="file"><source file="/images/c.qcow2"/><target dev="vdc"/><boot order="no"/></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "vdc" || mixed[0].Source != "/images/c.qcow2" {
		t.Fatalf("one invalid order among valid disks: %+v", mixed)
	}
	if disksWithInvalidBootOrder("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if disksWithInvalidBootOrder("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersInvalidDiskBootOrder(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskBootOrders": []missingDiskBootOrder{{Target: "vda", Source: "/images/data.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskbootorder", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘引导顺序", "order", "不改磁盘", "data-tip", "没有写明磁盘目标", "磁盘没有写明引导顺序", "vda", "/images/data.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskbootorder", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些数据盘已有 boot") {
		t.Fatal("empty data rendered the missing notice")
	}
}
