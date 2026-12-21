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
