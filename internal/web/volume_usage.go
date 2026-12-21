package web

import (
	"context"
	"path/filepath"
	"strings"

	"webvirtcloud-go/internal/libvirt"
)

type volumeUsage struct {
	VM     string
	Target string
}

func (s *Server) volumeUsages(ctx context.Context, hostID string, volumes []libvirt.Volume) (map[string][]volumeUsage, error) {
	paths := make([]string, 0, len(volumes))
	byPath := map[string][]string{}
	for _, volume := range volumes {
		cleaned := cleanUsagePath(volume.Path)
		if cleaned == "" || volume.Name == "" {
			continue
		}
		if _, seen := byPath[cleaned]; !seen {
			paths = append(paths, cleaned)
		}
		byPath[cleaned] = append(byPath[cleaned], volume.Name)
	}
	out := map[string][]volumeUsage{}
	if len(paths) == 0 {
		return out, nil
	}
	refs, err := s.libvirt.VolumeReferences(ctx, hostID, paths)
	if err != nil {
		return nil, err
	}
	for path, names := range byPath {
		for _, ref := range refs[path] {
			target := ref.Target
			if target == "" {
				target = "快照链"
			}
			for _, name := range names {
				out[name] = append(out[name], volumeUsage{VM: ref.VM, Target: target})
			}
		}
	}
	return out, nil
}

func cleanUsagePath(value string) string {
	value = strings.TrimSpace(value)
	if value == "" || value == "-" || !strings.HasPrefix(value, "/") || strings.Contains(value, "..") {
		return ""
	}
	return filepath.Clean(value)
}

func volumePathMatches(volumePath, source string) bool {
	volumePath = strings.TrimSpace(volumePath)
	source = strings.TrimSpace(source)
	if volumePath == "" || source == "" || source == "-" {
		return false
	}
	return filepath.Clean(volumePath) == filepath.Clean(source)
}

func volumeUsageText(usages []volumeUsage) string {
	if len(usages) == 0 {
		return "未发现虚拟机引用"
	}
	parts := make([]string, 0, len(usages))
	for _, usage := range usages {
		parts = append(parts, usage.VM+" · "+usage.Target)
	}
	return strings.Join(parts, "，")
}
