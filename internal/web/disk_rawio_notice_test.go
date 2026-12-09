package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutRawIO(t *testing.T) {
	if disksWithoutRawIO(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a disk was marked")
	}
	missing := disksWithoutRawIO(`<domain><devices><disk type="block" device="disk"><driver name="qemu"></driver><source dev="/dev/vdb"></source><target dev="vdb"></target></disk></devices></domain>`)
	if len(missing) != 1 || missing[0].Target != "vdb" || missing[0].Source != "/dev/vdb" {
		t.Fatal("block disk without rawio was not marked")
	}
	blank := disksWithoutRawIO(`<domain><devices><disk device="lun"><source dev="/dev/sdc" rawio="  "></source><target dev="sdc"></target></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "sdc" || blank[0].Source != "/dev/sdc" {
		t.Fatal("blank rawio was not marked")
	}
	other := disksWithoutRawIO(`<domain><devices><disk device="disk"><source dev="/dev/sdd" rawio="maybe"></source><target dev="sdd"></target></disk></devices></domain>`)
	if len(other) != 1 || other[0].Target != "sdd" || other[0].Source != "/dev/sdd" {
		t.Fatal("unknown rawio was not marked")
	}
	for _, value := range []string{"yes", "no", " Yes ", "NO"} {
		xmlText := `<domain><devices><disk device="disk"><source dev="/dev/vdb" rawio="` + value + `"></source><target dev="vdb"></target></disk></devices></domain>`
		if disksWithoutRawIO(xmlText) != nil {
			t.Fatalf("known rawio %q was marked", value)
		}
	}
	if disksWithoutRawIO(`<domain><devices><disk type="file" device="disk"><driver name="qemu"></driver><source file="/images/data.qcow2"></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("file disk was marked")
	}
	if disksWithoutRawIO(`<domain><devices><disk device="cdrom"><source dev="/dev/sr0"></source><target dev="sda"></target></disk></devices></domain>`) != nil {
		t.Fatal("optical disk was marked")
	}
	if disksWithoutRawIO(`<domain><devices><disk device="floppy"><source dev="/dev/fd0"></source><target dev="fda"></target></disk></devices></domain>`) != nil {
		t.Fatal("floppy was marked")
	}
	mixed := disksWithoutRawIO(`<domain><devices><disk device="disk"><source dev="/dev/vda" rawio="yes"></source><target dev="vda"></target></disk><disk device="disk"><driver name="qemu"></driver><source dev="/dev/vdb"></source><target dev="vdb"></target></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "vdb" || mixed[0].Source != "/dev/vdb" {
		t.Fatal("one unset rawio among known values was not marked")
	}
	if disksWithoutRawIO("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if disksWithoutRawIO("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskRawIO(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskRawIO": []missingDiskRawIO{{Target: "vdb", Source: "/dev/vdb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskrawio", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘没有写明原始 IO", "yes", "no", "不改磁盘", "data-tip", "没有写明磁盘驱动名称", "vdb", "/dev/vdb", "未写目标", "文件来源和光驱不参与"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskrawio", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些数据盘的 source 是块设备") {
		t.Fatal("empty data rendered the missing notice")
	}
}
