package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutSnapshotPolicy(t *testing.T) {
	if disksWithoutSnapshotPolicy(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a disk was marked")
	}
	missing := disksWithoutSnapshotPolicy(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"></source><target dev="vda" bus="virtio"></target></disk></devices></domain>`)
	if len(missing) != 1 || missing[0].Target != "vda" || missing[0].Source != "/images/web.qcow2" {
		t.Fatal("data disk without a snapshot policy was not marked")
	}
	blank := disksWithoutSnapshotPolicy(`<domain><devices><disk device="disk" snapshot="  "><source dev="/dev/vdb"></source><target dev="vdb"></target></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "vdb" || blank[0].Source != "/dev/vdb" {
		t.Fatal("blank snapshot policy was not marked")
	}
	other := disksWithoutSnapshotPolicy(`<domain><devices><disk device="lun" snapshot="manual"><source name="pool/vol"></source><target dev="sda"></target></disk></devices></domain>`)
	if len(other) != 1 || other[0].Target != "sda" || other[0].Source != "pool/vol" {
		t.Fatal("unknown snapshot policy was not marked")
	}
	if disksWithoutSnapshotPolicy(`<domain><devices><disk device="cdrom" snapshot=""><target dev="sda" bus="sata"></target></disk></devices></domain>`) != nil {
		t.Fatal("optical disk was marked")
	}
	for _, policy := range []string{"internal", "external", "no", " External "} {
		xmlText := `<domain><devices><disk device="disk" snapshot="` + policy + `"><target dev="vda"></target></disk></devices></domain>`
		if disksWithoutSnapshotPolicy(xmlText) != nil {
			t.Fatalf("known snapshot policy %q was marked", policy)
		}
	}
	mixed := disksWithoutSnapshotPolicy(`<domain><devices><disk device="disk" snapshot="no"><target dev="vda"></target></disk><disk device="floppy"><source file="/images/boot.img"></source><target dev="fda"></target></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "fda" || mixed[0].Source != "/images/boot.img" {
		t.Fatal("one unset policy among known policies was not marked")
	}
	if disksWithoutSnapshotPolicy("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if disksWithoutSnapshotPolicy("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskSnapshotPolicy(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskSnapshotPolicies": []missingDiskSnapshotPolicy{{Target: "vda", Source: "/images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisksnapshotpolicy", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘快照策略", "internal", "external", "不改磁盘", "data-tip", "没有进入备份链", "vda", "/images/web.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisksnapshotpolicy", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些数据盘没有把 snapshot") {
		t.Fatal("empty data rendered the missing notice")
	}
}
