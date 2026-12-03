package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskDeviceWriteBytes reports that a readable definition has at
// least one data disk whose source path has no write_bytes_sec under
// blkiotune device. That disk then has no cgroup write-byte ceiling. The
// iotune write_bytes_sec limit and a per-device write IOPS limit are
// separate notices and are not consulted here. Optical media is not a data
// disk. A disk without a source path cannot be matched to a device entry
// and is not marked. A definition that cannot be parsed is not marked, so
// a lookup failure is not shown as a missing ceiling. The result never
// changes disks.
func missingDiskDeviceWriteBytes(xmlText string) bool {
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
				Path       string `xml:"path"`
				WriteBytes string `xml:"write_bytes_sec"`
			} `xml:"device"`
		} `xml:"blkiotune"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	limited := map[string]bool{}
	for _, device := range parsed.BlkioTune.Devices {
		path := strings.TrimSpace(device.Path)
		if path != "" && strings.TrimSpace(device.WriteBytes) != "" {
			limited[path] = true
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
		if !limited[path] {
			return true
		}
	}
	return false
}
