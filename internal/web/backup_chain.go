package web

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"sort"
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
		if strings.TrimSpace(item.Name) == name {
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

// snapshotMarkDigest is SHA-256 of the snapshot's recorded disk and memory
// marks. It is not a hash of disk bytes and does not prove a whole-VM restore.
func snapshotMarkDigest(item libvirt.Snapshot) (string, error) {
	if libvirt.ValidateName(item.Name) != nil {
		return "", fmt.Errorf("恢复点名称无效")
	}
	if strings.TrimSpace(item.XMLError) != "" || strings.TrimSpace(item.XML) == "" {
		return "", fmt.Errorf("无法读取快照标记，演练未记录")
	}
	disks, memory, err := snapshotMarks(item.XML)
	if err != nil {
		return "", fmt.Errorf("无法读取快照标记，演练未记录")
	}
	lines := make([]string, 0, len(disks)+2)
	lines = append(lines, "name="+item.Name)
	lines = append(lines, "memory="+memory)
	for _, disk := range disks {
		lines = append(lines, "disk="+disk.name+" snapshot="+disk.mode)
	}
	sum := sha256.Sum256([]byte(strings.Join(lines, "\n")))
	return hex.EncodeToString(sum[:]), nil
}

type snapshotDiskMark struct {
	name string
	mode string
}

func snapshotMarks(value string) ([]snapshotDiskMark, string, error) {
	var parsed struct {
		Disks []struct {
			Name     string `xml:"name,attr"`
			Snapshot string `xml:"snapshot,attr"`
		} `xml:"disks>disk"`
		Memory struct {
			Snapshot string `xml:"snapshot,attr"`
		} `xml:"memory"`
	}
	if err := xml.Unmarshal([]byte(value), &parsed); err != nil {
		return nil, "", err
	}
	disks := make([]snapshotDiskMark, 0, len(parsed.Disks))
	for _, disk := range parsed.Disks {
		name := strings.TrimSpace(disk.Name)
		if !validDiskTarget(name) {
			continue
		}
		mode := strings.ToLower(strings.TrimSpace(disk.Snapshot))
		if mode == "" {
			mode = "internal"
		}
		switch mode {
		case "internal", "external", "no", "manual":
		default:
			mode = "unknown"
		}
		disks = append(disks, snapshotDiskMark{name: name, mode: mode})
	}
	sort.Slice(disks, func(i, j int) bool { return disks[i].name < disks[j].name })
	memory := strings.ToLower(strings.TrimSpace(parsed.Memory.Snapshot))
	switch memory {
	case "", "internal", "external", "no":
		if memory == "" {
			memory = "none"
		}
	default:
		memory = "unknown"
	}
	return disks, memory, nil
}

func findSnapshot(items []libvirt.Snapshot, name string) (libvirt.Snapshot, bool) {
	name = strings.TrimSpace(name)
	for _, item := range items {
		if item.Name == name {
			return item, true
		}
	}
	return libvirt.Snapshot{}, false
}

func validDiskTarget(name string) bool {
	if name == "" || len(name) > 32 {
		return false
	}
	for _, ch := range name {
		switch {
		case ch >= 'a' && ch <= 'z', ch >= 'A' && ch <= 'Z', ch >= '0' && ch <= '9', ch == '_', ch == '-':
		default:
			return false
		}
	}
	return true
}

func attachSnapshotMarkDigests(items []libvirt.Snapshot) {
	for i := range items {
		digest, err := snapshotMarkDigest(items[i])
		if err != nil {
			continue
		}
		items[i].MarkDigest = digest
	}
}
