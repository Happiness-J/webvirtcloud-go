package web

import (
	"fmt"
	"strings"

	"webvirtcloud-go/internal/libvirt"
)

func backupChainReady(items []libvirt.Backup) bool {
	seen := map[string]bool{}
	for _, item := range items {
		if item.Name == "" || seen[item.Name] {
			return false
		}
		seen[item.Name] = true
	}
	for _, item := range items {
		if item.Parent != "" && !seen[item.Parent] {
			return false
		}
	}
	return true
}

// knownSnapshot reports whether name is one of this VM's libvirt snapshots.
// Incremental checkpoints are not accepted: they cannot roll a disk back.
func knownSnapshot(items []libvirt.Snapshot, name string) bool {
	name = strings.TrimSpace(name)
	if name == "" {
		return false
	}
	for _, item := range items {
		if item.Name == name {
			return true
		}
	}
	return false
}

func snapshotDrillError(items []libvirt.Snapshot, name string) error {
	if libvirt.ValidateName(name) != nil {
		return fmt.Errorf("恢复点名称无效")
	}
	if !knownSnapshot(items, name) {
		return fmt.Errorf("恢复点不存在，请填写这台虚拟机已有的快照名称")
	}
	return nil
}
