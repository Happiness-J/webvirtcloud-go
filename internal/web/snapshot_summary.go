package web

import "webvirtcloud-go/internal/libvirt"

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
