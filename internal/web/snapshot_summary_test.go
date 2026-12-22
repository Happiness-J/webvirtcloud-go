package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

func TestSummarizeSnapshotsCountsTree(t *testing.T) {
	got := summarizeSnapshots([]libvirt.Snapshot{
		{Name: "base", Depth: 0},
		{Name: "child", Parent: "base", Depth: 1, Current: true},
		{Name: "leaf", Parent: "child", Depth: 2},
	})
	if got.Count != 3 || got.Current != "child" || got.Depth != 2 || len(got.Parents) != 2 {
		t.Fatalf("summary = %#v", got)
	}
	if got.Parents[0].Name != "base" || got.Parents[0].Children != 1 || got.Parents[1].Children != 1 {
		t.Fatalf("parents = %#v", got.Parents)
	}
}

func TestSummarizeSnapshotsEmpty(t *testing.T) {
	got := summarizeSnapshots(nil)
	if got.Count != 0 || got.Current != "" || len(got.Parents) != 0 {
		t.Fatalf("empty = %#v", got)
	}
}

func TestSnapshotTreeRendersSummary(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	shots := []libvirt.Snapshot{{Name: "base", Kind: "internal"}, {Name: "child", Parent: "base", Depth: 1, Current: true, Kind: "external"}}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Host": store.Host{ID: "host"}, "VM": "web", "Video": videoDevice{}, "MaxMemoryBytes": uint64(1024), "Balloon": balloonView{},
		"Detail":    libvirt.DomainDetail{Domain: libvirt.Domain{Name: "web", State: "shut off"}, Snapshots: shots},
		"Boot":      bootInventory{},
		"Snapshots": summarizeSnapshots(shots),
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"快照摘要", "共 2 份", "child", "base", "不会删除"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s", want)
		}
	}
}

func TestCheckpointRestoreMatchesOnlyASeparateSnapshot(t *testing.T) {
	backups := []libvirt.Backup{{Name: "cp-base"}, {Name: "cp-next", Parent: "cp-base"}}
	shots := []libvirt.Snapshot{{Name: "snap-base", Kind: "internal"}, {Name: "cp-next", Kind: "external"}}
	got := checkpointRestoreMatch(backups, shots)
	if got.Checkpoint != "cp-next" || got.Snapshot == nil || got.Snapshot.Name != "cp-next" || got.Snapshot.Kind != "external" {
		t.Fatalf("match = %#v", got)
	}
	if snapshotNamed(shots, "cp-base") {
		t.Fatal("a checkpoint name without a snapshot was treated as restorable")
	}
	if checkpointRestoreMatch(backups, nil).Snapshot != nil {
		t.Fatal("checkpoints alone must not produce a restore target")
	}
}

func TestCheckpointRestoreGuideDoesNotRestoreACheckpoint(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	backups := []libvirt.Backup{{Name: "cp-base"}}
	shots := []libvirt.Snapshot{{Name: "snap-base", Kind: "internal"}}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Host": store.Host{ID: "host"}, "VM": "web", "Video": videoDevice{}, "MaxMemoryBytes": uint64(1024), "Balloon": balloonView{},
		"Detail":    libvirt.DomainDetail{Domain: libvirt.Domain{Name: "web", State: "shut off"}, Backups: backups, Snapshots: shots},
		"Boot":      bootInventory{},
		"Snapshots": summarizeSnapshots(shots),
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"整机恢复向导", "检查点名称不会变成快照", "先创建快照", "checkpoint-restore", "这些检查点都没有同名快照"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s", want)
		}
	}
	if strings.Contains(body, `name="action" value="backup-restore"`) || strings.Contains(body, "从检查点恢复磁盘") {
		t.Fatal("checkpoint guide offered a checkpoint disk restore")
	}
	matched := page
	matched.Data = map[string]any{
		"Host": store.Host{ID: "host"}, "VM": "web", "Video": videoDevice{}, "MaxMemoryBytes": uint64(1024), "Balloon": balloonView{},
		"Detail": libvirt.DomainDetail{Domain: libvirt.Domain{Name: "web", State: "shut off"}, Backups: backups, Snapshots: []libvirt.Snapshot{{Name: "cp-base", Kind: "internal"}}},
		"Boot":   bootInventory{}, "Snapshots": summarizeSnapshots([]libvirt.Snapshot{{Name: "cp-base", Kind: "internal"}}),
	}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "base", matched); err != nil {
		t.Fatal(err)
	}
	body = rendered.String()
	if !strings.Contains(body, `value="snapshot-revert"`) || !strings.Contains(body, `value="cp-base"`) || !strings.Contains(body, "这不是从检查点恢复") {
		t.Fatal("same-name snapshot was not offered as a snapshot revert")
	}
	if strings.Contains(body, `value="backup-restore"`) {
		t.Fatal("same-name snapshot still posted a checkpoint restore")
	}
}
