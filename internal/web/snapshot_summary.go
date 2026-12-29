package web

import (
	"fmt"
	"strings"

	"webvirtcloud-go/internal/libvirt"
)

// snapshotSummary counts the existing snapshot tree. It never deletes or
// restores a snapshot.
type snapshotSummary struct {
	Count   int
	Current string
	Depth   int
	Parents []snapshotParent
}

type snapshotParent struct {
	Name     string
	Children int
}

func summarizeSnapshots(items []libvirt.Snapshot) snapshotSummary {
	summary := snapshotSummary{}
	children := map[string]int{}
	for _, item := range items {
		summary.Count++
		if item.Depth > summary.Depth {
			summary.Depth = item.Depth
		}
		if item.Current && summary.Current == "" {
			summary.Current = item.Name
		}
		if item.Parent != "" {
			children[item.Parent]++
		}
	}
	for _, item := range items {
		if children[item.Name] > 0 {
			summary.Parents = append(summary.Parents, snapshotParent{Name: item.Name, Children: children[item.Name]})
		}
	}
	return summary
}

// checkpointRestore is the only recovery path a checkpoint page can offer.
// A checkpoint is not restorable. The guide may point at a snapshot only when
// that snapshot was created separately and carries the same name. It never
// turns the checkpoint into a disk rollback.
type checkpointRestore struct {
	Checkpoint string
	Snapshot   *libvirt.Snapshot
}

func checkpointRestoreMatch(backups []libvirt.Backup, snapshots []libvirt.Snapshot) checkpointRestore {
	byName := map[string]libvirt.Snapshot{}
	for _, snapshot := range snapshots {
		if snapshot.Name == "" {
			continue
		}
		if _, seen := byName[snapshot.Name]; !seen {
			byName[snapshot.Name] = snapshot
		}
	}
	for _, backup := range backups {
		snapshot, ok := byName[backup.Name]
		if !ok {
			continue
		}
		found := snapshot
		return checkpointRestore{Checkpoint: backup.Name, Snapshot: &found}
	}
	return checkpointRestore{}
}

func snapshotNamed(snapshots []libvirt.Snapshot, name string) bool {
	for _, snapshot := range snapshots {
		if snapshot.Name == name {
			return true
		}
	}
	return false
}

// checkpointActiveGuest reports whether libvirt can create or delete a
// checkpoint. Both operations need a running or paused QEMU process; a
// shut-off domain returns "Operation not supported" and leaves the bitmap
// unchanged. Paused is still active: the process is alive and the bitmap
// can be updated.
func checkpointActiveGuest(state string) error {
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "running", "paused":
		return nil
	default:
		return fmt.Errorf("检查点需要虚拟机正在运行或已挂起。libvirt 不能在关机状态创建或删除检查点，请先启动。磁盘没有被修改。")
	}
}

// knownCheckpoint reports whether name is one of this VM's checkpoints.
func knownCheckpoint(items []libvirt.Backup, name string) bool {
	name = strings.TrimSpace(name)
	if name == "" {
		return false
	}
	for _, item := range items {
		if strings.TrimSpace(item.Name) == name {
			return true
		}
	}
	return false
}

// snapshotRevertError refuses an external snapshot that still has children.
// snapshot-revert of that parent rewrites the active disk chain, including
// disks the snapshot itself marked snapshot='no'. The panel does not pass
// --force, and it must not queue a revert that can leave the guest on a new
// overlay. A leaf external snapshot and an internal snapshot stay allowed.
func snapshotRevertError(items []libvirt.Snapshot, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil
	}
	item, ok := findSnapshot(items, name)
	if !ok || item.Kind != "external" {
		return nil
	}
	children := 0
	for _, candidate := range items {
		if candidate.Parent == name {
			children++
		}
	}
	if children == 0 {
		return nil
	}
	return fmt.Errorf("不能恢复外部快照 %s：它下面还有 %d 份子快照。恢复会改写活动磁盘链。请先删除子快照。虚拟机和磁盘都没有被修改", name, children)
}

// snapshotDeleteError refuses a parent while children still exist.
// Plain snapshot-delete keeps those children and only merges this layer.
// The panel does not pass --children, so it must not imply a cascade.
func snapshotDeleteError(items []libvirt.Snapshot, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil
	}
	children := 0
	for _, item := range items {
		if item.Parent == name {
			children++
		}
	}
	if children > 0 {
		return fmt.Errorf("快照 %s 下面还有 %d 份子快照。默认删除不会级联，请先删除子快照", name, children)
	}
	item, ok := findSnapshot(items, name)
	if !ok || item.Kind != "external" || item.Parent == "" {
		return nil
	}
	parent, found := findSnapshot(items, item.Parent)
	if found && parent.Kind != "" && parent.Kind != "external" {
		return fmt.Errorf("外部快照 %s 的父快照 %s 不是外部快照，libvirt 不能删除这一层", name, item.Parent)
	}
	return nil
}
