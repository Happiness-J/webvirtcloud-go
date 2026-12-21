package web

import (
	"testing"

	"webvirtcloud-go/internal/libvirt"
)

func TestBackupChainReady(t *testing.T) {
	items := []libvirt.Backup{{Name: "base"}, {Name: "next", Parent: "base"}}
	if !backupChainReady(items) {
		t.Fatal("valid chain rejected")
	}
	if backupChainReady([]libvirt.Backup{{Name: "next", Parent: "missing"}}) {
		t.Fatal("missing parent accepted")
	}
}

func TestKnownSnapshotRequiresExistingName(t *testing.T) {
	items := []libvirt.Snapshot{{Name: "base-mark"}, {Name: "later"}}
	if !knownSnapshot(items, "base-mark") {
		t.Fatal("existing snapshot rejected")
	}
	for _, name := range []string{"", "missing", "checkpoint-only"} {
		if knownSnapshot(items, name) {
			t.Fatalf("unknown snapshot %q accepted", name)
		}
	}
}

func TestSnapshotDrillError(t *testing.T) {
	items := []libvirt.Snapshot{{Name: "base-mark"}}
	if err := snapshotDrillError(items, "base-mark"); err != nil {
		t.Fatal(err)
	}
	if err := snapshotDrillError(items, "missing"); err == nil || err.Error() != "恢复点不存在，请填写这台虚拟机已有的快照名称" {
		t.Fatalf("missing = %v", err)
	}
	if err := snapshotDrillError(items, "../disk"); err == nil || err.Error() != "恢复点名称无效" {
		t.Fatalf("invalid = %v", err)
	}
}

func TestSnapshotMarkDigestStableAndRejectsUnreadable(t *testing.T) {
	item := libvirt.Snapshot{
		Name: "base-mark",
		XML:  `<domainsnapshot><name>base-mark</name><memory snapshot="no"/><disks><disk name="vdb" snapshot="external"/><disk name="vda" snapshot="internal"/></disks></domainsnapshot>`,
	}
	first, err := snapshotMarkDigest(item)
	if err != nil {
		t.Fatal(err)
	}
	second, err := snapshotMarkDigest(item)
	if err != nil || second != first || len(first) != 64 {
		t.Fatalf("digest = %q err=%v", second, err)
	}
	reordered := item
	reordered.XML = `<domainsnapshot><disks><disk name="vda"/><disk name="vdb" snapshot="external"/></disks><memory snapshot="no"/></domainsnapshot>`
	again, err := snapshotMarkDigest(reordered)
	if err != nil || again != first {
		t.Fatalf("order changed digest: %q %q %v", first, again, err)
	}
	changed := item
	changed.XML = `<domainsnapshot><memory snapshot="internal"/><disks><disk name="vda" snapshot="internal"/></disks></domainsnapshot>`
	other, err := snapshotMarkDigest(changed)
	if err != nil || other == first {
		t.Fatalf("different marks hashed the same: %q", other)
	}
	for _, bad := range []libvirt.Snapshot{
		{Name: "base-mark", XMLError: "dump failed"},
		{Name: "base-mark", XML: "<not-xml"},
		{Name: "../escape", XML: item.XML},
	} {
		if _, err := snapshotMarkDigest(bad); err == nil {
			t.Fatalf("accepted unusable snapshot %#v", bad)
		}
	}
}

func TestSnapshotMarksSkipUnsafeTargets(t *testing.T) {
	disks, memory, err := snapshotMarks(`<domainsnapshot><memory snapshot="external"/><disks><disk name="vda" snapshot="internal"/><disk name="../x" snapshot="external"/><disk name="sda" snapshot="weird"/></disks></domainsnapshot>`)
	if err != nil {
		t.Fatal(err)
	}
	if memory != "external" || len(disks) != 2 || disks[0].name != "sda" || disks[0].mode != "unknown" || disks[1].name != "vda" || disks[1].mode != "internal" {
		t.Fatalf("marks = %#v memory=%s", disks, memory)
	}
}
