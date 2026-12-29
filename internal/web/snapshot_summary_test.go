package web

import (
	"os"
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

func TestSnapshotRevertErrorRefusesExternalParent(t *testing.T) {
	items := []libvirt.Snapshot{
		{Name: "base", Kind: "external"},
		{Name: "child", Parent: "base", Kind: "external"},
	}
	err := snapshotRevertError(items, "base")
	if err == nil || !strings.Contains(err.Error(), "子快照") || !strings.Contains(err.Error(), "没有被修改") {
		t.Fatalf("external parent revert = %v", err)
	}
	if err := snapshotRevertError(items, "child"); err != nil {
		t.Fatalf("external leaf revert = %v", err)
	}
	internal := []libvirt.Snapshot{{Name: "base", Kind: "internal"}, {Name: "child", Parent: "base", Kind: "internal"}}
	if err := snapshotRevertError(internal, "base"); err != nil {
		t.Fatalf("internal parent revert = %v", err)
	}
	if err := snapshotRevertError(items, "missing"); err != nil {
		t.Fatalf("missing revert = %v", err)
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

func TestSnapshotDeleteRejectsParentWithChildren(t *testing.T) {
	items := []libvirt.Snapshot{
		{Name: "base"},
		{Name: "child", Parent: "base"},
		{Name: "other"},
	}
	err := snapshotDeleteError(items, "base")
	if err == nil || !strings.Contains(err.Error(), "base") || !strings.Contains(err.Error(), "1") || !strings.Contains(err.Error(), "不会级联") {
		t.Fatalf("parent delete = %v", err)
	}
	if err := snapshotDeleteError(items, "child"); err != nil {
		t.Fatalf("leaf delete = %v", err)
	}
	if err := snapshotDeleteError(items, "missing"); err != nil {
		t.Fatalf("unknown delete = %v", err)
	}
	mixed := []libvirt.Snapshot{
		{Name: "base", Kind: "internal"},
		{Name: "overlay", Parent: "base", Kind: "external"},
	}
	err = snapshotDeleteError(mixed, "overlay")
	if err == nil || !strings.Contains(err.Error(), "不是外部快照") || !strings.Contains(err.Error(), "base") {
		t.Fatalf("mixed parent = %v", err)
	}
	external := []libvirt.Snapshot{
		{Name: "base", Kind: "external"},
		{Name: "overlay", Parent: "base", Kind: "external"},
	}
	if err := snapshotDeleteError(external, "overlay"); err != nil {
		t.Fatalf("external child of an external parent = %v", err)
	}
	if err := snapshotDeleteError([]libvirt.Snapshot{{Name: "only", Kind: "external"}}, "only"); err != nil {
		t.Fatalf("lone external = %v", err)
	}
}

func TestSnapshotDeleteKeepsListParentWhenXMLOmitsIt(t *testing.T) {
	items := []libvirt.Snapshot{
		{Name: "base", Kind: "internal"},
		{Name: "child", Parent: "base", Kind: "external"},
	}
	if err := snapshotDeleteError(items, "base"); err == nil || !strings.Contains(err.Error(), "子快照") {
		t.Fatalf("list parent hidden by empty xml parent = %v", err)
	}
}

func TestKnownSnapshotMatchesExistingName(t *testing.T) {
	items := []libvirt.Snapshot{{Name: "base"}, {Name: "child", Parent: "base"}}
	if !knownSnapshot(items, "base") {
		t.Fatal("existing snapshot was not recognized")
	}
	if knownSnapshot(items, "missing") || knownSnapshot(items, "") {
		t.Fatal("missing name was treated as an existing snapshot")
	}
	if !knownSnapshot(items, " base ") {
		t.Fatal("surrounding spaces hid an existing snapshot")
	}
}

func TestSnapshotDeleteCopyRefusesChildren(t *testing.T) {
	data, err := os.ReadFile("templates/vm_detail.html")
	if err != nil {
		t.Fatal(err)
	}
	body := string(data)
	if strings.Contains(body, "下面的恢复点也会受影响") || strings.Contains(body, "一起受影响") {
		t.Fatal("snapshot delete still implies children are removed with the parent")
	}
	for _, want := range []string{"有子快照时会直接拒绝，不会级联删除", "有子快照时会拒绝，不会级联删除", "父快照不是外部快照时，libvirt 不能删除这一层"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s", want)
		}
	}
}

func TestViewerSnapshotTreeHasNoActions(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	shots := []libvirt.Snapshot{{Name: "base", Kind: "internal"}, {Name: "child", Parent: "base", Depth: 1, Kind: "external", Current: true}}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "viewer"}, Data: map[string]any{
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
	for _, want := range []string{"快照树", "base", "child", "父快照", "链起点"} {
		if !strings.Contains(body, want) {
			t.Fatalf("viewer tree missing %s", want)
		}
	}
	for _, banned := range []string{`value="snapshot-create"`, `value="snapshot-delete"`, `value="snapshot-revert"`, ">创建快照<", ">删除快照<", ">恢复快照<"} {
		if strings.Contains(body, banned) {
			t.Fatalf("viewer tree still offers %s", banned)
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

func TestKnownCheckpointMatchesExistingName(t *testing.T) {
	items := []libvirt.Backup{{Name: "nightly"}, {Name: "hourly", Parent: "nightly"}}
	if !knownCheckpoint(items, "hourly") || !knownCheckpoint(items, " hourly ") {
		t.Fatal("existing checkpoint was not recognized")
	}
	if knownCheckpoint(items, "fresh") || knownCheckpoint(items, "") {
		t.Fatal("missing checkpoint was treated as existing")
	}
}

func TestCheckpointNeedsRunningGuest(t *testing.T) {
	for _, state := range []string{"running", "paused", "RUNNING"} {
		if err := checkpointActiveGuest(state); err != nil {
			t.Fatalf("state %q was refused: %v", state, err)
		}
	}
	for _, state := range []string{"shut off", "crashed", "shutdown", "pmsuspended", "", "unknown"} {
		err := checkpointActiveGuest(state)
		if err == nil || !strings.Contains(err.Error(), "不能在关机状态") {
			t.Fatalf("state %q error = %v", state, err)
		}
	}
}

func TestCheckpointParentDeleteIsAllowed(t *testing.T) {
	items := []libvirt.Backup{
		{Name: "base"},
		{Name: "child", Parent: "base"},
		{Name: "other"},
	}
	if !knownCheckpoint(items, "base") || !knownCheckpoint(items, "child") {
		t.Fatal("parent and child must both stay addressable before delete")
	}
	if items[1].Parent != "base" {
		t.Fatal("child parent changed before delete")
	}
}

func TestCheckpointDeleteCopyAllowsParent(t *testing.T) {
	data, err := os.ReadFile("templates/vm_detail.html")
	if err != nil {
		t.Fatal(err)
	}
	body := string(data)
	if strings.Contains(body, "有子检查点时会拒绝") {
		t.Fatal("checkpoint delete still refuses a parent while a child remains")
	}
	if !strings.Contains(body, "子检查点会改接到上一份检查点") {
		t.Fatal("checkpoint delete no longer explains that the child is reparented")
	}
}
