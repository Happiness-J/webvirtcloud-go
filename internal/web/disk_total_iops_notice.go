package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskTotalIOPS reports that a readable definition has at least
// one data disk and that disk does not set iotune total_iops_sec.
// Combined disk operations then have no count ceiling. Read and write
// IOPS limits, total byte throughput, and the domain IO weight are
// separate notices and are not consulted here. Optical media is not a
// data disk. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as a missing ceiling. The result never
// changes disks.
func missingDiskTotalIOPS(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				IOTune struct {
					TotalIOPS *int64 `xml:"total_iops_sec"`
				} `xml:"iotune"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, disk := range parsed.Devices.Disks {
		if disk.Device != "disk" {
			continue
		}
		if disk.IOTune.TotalIOPS == nil {
			return true
		}
	}
	return false
}
