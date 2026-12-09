package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutRemovable(t *testing.T) {
	if disksWithoutRemovable(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a disk was marked")
	}
	missing := disksWithoutRemovable(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"></source><target dev="vda" bus="virtio"></target></disk></devices></domain>`)
	if len(missing) != 1 || missing[0].Target != "vda" || missing[0].Source != "/images/web.qcow2" {
		t.Fatal("data disk without removable was not marked")
	}
	blank := disksWithoutRemovable(`<domain><devices><disk device="lun"><source dev="/dev/vdb"></source><target dev="vdb" removable="  "></target></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "vdb" || blank[0].Source != "/dev/vdb" {
		t.Fatal("blank removable was not marked")
	}
	other := disksWithoutRemovable(`<domain><devices><disk device="floppy"><source name="pool/vol"></source><target dev="fda" removable="maybe"></target></disk></devices></domain>`)
	if len(other) != 1 || other[0].Target != "fda" || other[0].Source != "pool/vol" {
		t.Fatal("unknown removable value was not marked")
	}
	if disksWithoutRemovable(`<domain><devices><disk device="cdrom"><target dev="sda" removable=""></target></disk></devices></domain>`) != nil {
		t.Fatal("optical disk was marked")
	}
	for _, value := range []string{"on", "off", " ON ", "Off"} {
		xmlText := `<domain><devices><disk device="disk"><target dev="vda" removable="` + value + `"></target></disk></devices></domain>`
		if disksWithoutRemovable(xmlText) != nil {
			t.Fatalf("known removable value %q was marked", value)
		}
	}
	mixed := disksWithoutRemovable(`<domain><devices><disk device="disk"><target dev="vda" removable="on"></target></disk><disk device="disk"><source file="/images/data.qcow2"></source><target dev="vdb"></target></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "vdb" || mixed[0].Source != "/images/data.qcow2" {
		t.Fatal("one unset removable among known values was not marked")
	}
	if disksWithoutRemovable("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if disksWithoutRemovable("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskRemovable(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskRemovables": []missingDiskRemovable{{Target: "vda", Source: "/images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskremovable", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘没有写明可移动", "removable", "不改磁盘", "data-tip", "没有写明磁盘设备种类", "vda", "/images/web.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskremovable", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些数据盘没有把 removable") {
		t.Fatal("empty data rendered the missing notice")
	}
}
