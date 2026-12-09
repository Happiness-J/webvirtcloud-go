package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutGeometry(t *testing.T) {
	if disksWithoutGeometry(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a disk was marked")
	}
	missing := disksWithoutGeometry(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"></source><target dev="vda" bus="virtio"></target></disk></devices></domain>`)
	if len(missing) != 1 || missing[0].Target != "vda" || missing[0].Source != "/images/web.qcow2" {
		t.Fatal("data disk without geometry was not marked")
	}
	partial := disksWithoutGeometry(`<domain><devices><disk device="disk"><source dev="/dev/vdb"></source><target dev="vdb"></target><geometry cyls="16383" heads="16"></geometry></disk></devices></domain>`)
	if len(partial) != 1 || partial[0].Target != "vdb" || partial[0].Source != "/dev/vdb" {
		t.Fatal("geometry missing one count was not marked")
	}
	blank := disksWithoutGeometry(`<domain><devices><disk device="lun"><source name="pool/vol"></source><target dev="sda"></target><geometry cyls=" " heads="16" secs="63"></geometry></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "sda" || blank[0].Source != "pool/vol" {
		t.Fatal("blank geometry count was not marked")
	}
	invalid := disksWithoutGeometry(`<domain><devices><disk device="disk"><target dev="vdc"></target><geometry cyls="0" heads="16" secs="63"></geometry></disk></devices></domain>`)
	if len(invalid) != 1 || invalid[0].Target != "vdc" {
		t.Fatal("zero geometry count was not marked")
	}
	if disksWithoutGeometry(`<domain><devices><disk device="cdrom"><target dev="sda" bus="sata"></target></disk></devices></domain>`) != nil {
		t.Fatal("optical disk was marked")
	}
	if disksWithoutGeometry(`<domain><devices><disk device="disk"><target dev="vda"></target><geometry cyls="16383" heads="16" secs="63"></geometry></disk></devices></domain>`) != nil {
		t.Fatal("complete geometry was marked")
	}
	mixed := disksWithoutGeometry(`<domain><devices><disk device="disk"><target dev="vda"></target><geometry cyls="1" heads="1" secs="1"></geometry></disk><disk device="floppy"><source file="/images/boot.img"></source><target dev="fda"></target></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "fda" || mixed[0].Source != "/images/boot.img" {
		t.Fatal("one incomplete geometry among complete disks was not marked")
	}
	if disksWithoutGeometry("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if disksWithoutGeometry("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskGeometry(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskGeometries": []missingDiskGeometry{{Target: "vda", Source: "/images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskgeometry", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘几何", "cyls", "heads", "secs", "不改磁盘", "data-tip", "没有写明磁盘目标", "vda", "/images/web.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskgeometry", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些磁盘没有写明 geometry") {
		t.Fatal("empty data rendered the missing notice")
	}
}
