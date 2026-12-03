package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskDeviceWeight reports that a readable definition has at least
// one data disk whose source path has no weight under blkiotune device.
// That disk then competes at the default cgroup weight. The domain-wide
// blkiotune weight is a separate notice and is not consulted here. Optical
// media is not a data disk. A disk without a source path cannot be matched
// to a device entry and is not marked. A definition that cannot be parsed
// is not marked, so a lookup failure is not shown as a missing weight. The
// result never changes disks.
func missingDiskDeviceWeight(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Source struct {
					File string `xml:"file,attr"`
					Dev  string `xml:"dev,attr"`
					Name string `xml:"name,attr"`
				} `xml:"source"`
			} `xml:"disk"`
		} `xml:"devices"`
		BlkioTune struct {
			Devices []struct {
				Path   string `xml:"path"`
				Weight string `xml:"weight"`
			} `xml:"device"`
		} `xml:"blkiotune"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	weighted := map[string]bool{}
	for _, device := range parsed.BlkioTune.Devices {
		path := strings.TrimSpace(device.Path)
		if path != "" && strings.TrimSpace(device.Weight) != "" {
			weighted[path] = true
		}
	}
	for _, disk := range parsed.Devices.Disks {
		if disk.Device != "disk" {
			continue
		}
		path := strings.TrimSpace(disk.Source.File)
		if path == "" {
			path = strings.TrimSpace(disk.Source.Dev)
		}
		if path == "" {
			path = strings.TrimSpace(disk.Source.Name)
		}
		if path == "" {
			continue
		}
		if !weighted[path] {
			return true
		}
	}
	return false
}
