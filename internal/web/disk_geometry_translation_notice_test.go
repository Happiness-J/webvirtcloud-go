package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutGeometryTranslation(t *testing.T) {
	if disksWithoutGeometryTranslation(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("no disks")
	}
	if disksWithoutGeometryTranslation(`<domain><devices><disk device="disk"><target dev="vda"></target><geometry cyls="1" heads="1" secs="1"></geometry></disk></devices></domain>`) != nil {
		t.Fatal("omitted trans")
	}
	if disksWithoutGeometryTranslation(`<domain><devices><disk device="disk"><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("geometry counts are not a translation")
	}
	if disksWithoutGeometryTranslation(`<domain><devices><disk device="cdrom"><geometry trans=""></geometry><target dev="sda"></target></disk></devices></domain>`) != nil {
		t.Fatal("optical disk")
	}
	got := disksWithoutGeometryTranslation(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"></source><geometry trans=""></geometry><target dev="vda"></target></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" {
		t.Fatalf("empty: %+v", got)
	}
	blank := disksWithoutGeometryTranslation(`<domain><devices><disk device="lun"><source dev="/dev/vdb"></source><geometry trans="  "></geometry><target dev="vdb"></target></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "vdb" || blank[0].Source != "/dev/vdb" {
		t.Fatalf("blank: %+v", blank)
	}
	other := disksWithoutGeometryTranslation(`<domain><devices><disk device="floppy"><source name="pool/vol"></source><geometry trans="chs"></geometry><target dev="fda"></target></disk></devices></domain>`)
	if len(other) != 1 || other[0].Target != "fda" || other[0].Source != "pool/vol" {
		t.Fatalf("other: %+v", other)
	}
	untyped := disksWithoutGeometryTranslation(`<domain><devices><disk><geometry trans="yes"></geometry><target dev="vdc"></target></disk></devices></domain>`)
	if len(untyped) != 1 || untyped[0].Target != "vdc" {
		t.Fatalf("omitted kind: %+v", untyped)
	}
	nested := disksWithoutGeometryTranslation(`<domain><devices><disk device="disk"><source file="/images/data.qcow2"></source><target dev="vda"><geometry trans="bad"></geometry></target></disk><disk device="disk"><geometry cyls="1" heads="1" secs="1" trans="auto"></geometry><target dev="vdb"></target></disk></devices></domain>`)
	if nested != nil {
		t.Fatalf("nested or known: %+v", nested)
	}
	outside := disksWithoutGeometryTranslation(`<domain><disk device="disk"><geometry trans=""></geometry><target dev="vda"></target></disk><devices></devices></domain>`)
	if outside != nil {
		t.Fatalf("outside devices: %+v", outside)
	}
	otherDevice := disksWithoutGeometryTranslation(`<domain><devices><controller type="scsi"><geometry trans=""></geometry></controller><disk device="disk"><geometry trans="lba"></geometry><target dev="vda"></target></disk></devices></domain>`)
	if otherDevice != nil {
		t.Fatalf("other device: %+v", otherDevice)
	}
	for _, value := range []string{"auto", " none ", "LBA", "lba"} {
		if disksWithoutGeometryTranslation(`<domain><devices><disk device="disk"><geometry trans="`+value+`"></geometry><target dev="vda"></target></disk></devices></domain>`) != nil {
			t.Fatalf("known %q", value)
		}
	}
	mixed := disksWithoutGeometryTranslation(`<domain><devices><disk device="disk"><geometry trans="auto"></geometry><target dev="vda"></target></disk><disk device="cdrom"><geometry trans=""></geometry><target dev="sda"></target></disk><disk device="disk"><source file="/images/data.qcow2"></source><geometry cyls="1" heads="1" secs="1" trans="bios"></geometry><target dev="vdb"></target></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "vdb" || mixed[0].Source != "/images/data.qcow2" {
		t.Fatalf("mixed: %+v", mixed)
	}
	if disksWithoutGeometryTranslation("<not") != nil {
		t.Fatal("broken xml")
	}
	if disksWithoutGeometryTranslation("  ") != nil {
		t.Fatal("blank definition")
	}
}

func TestVMDetailRendersMissingDiskGeometryTranslation(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskGeometryTranslations": []missingDiskGeometryTranslation{{Target: "vda", Source: "/images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskgeometrytranslation", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘几何转换", "trans", "不显示转换方式", "不改磁盘", "data-tip", "没有写明磁盘几何", "vda", "/images/web.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "trans=") || strings.Contains(body, "bios") {
		t.Fatal("notice showed a translation")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskgeometrytranslation", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些数据盘已填写 geometry trans") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 trans，没有数据盘，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
