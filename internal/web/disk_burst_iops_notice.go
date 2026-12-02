package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskBurstIOPS reports that a readable definition has at least
// one data disk and that disk does not set both iotune total_iops_sec_max
// and total_iops_sec_max_length. Short bursts then have no extra count
// ceiling. The sustained total_iops_sec limit is a separate notice and is
// not consulted here. Optical media is not a data disk. A definition that
// cannot be parsed is not marked, so a lookup failure is not shown as a
// missing burst ceiling. The result never changes disks.
func missingDiskBurstIOPS(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				IOTune struct {
					Max    *int64 `xml:"total_iops_sec_max"`
					Length *int64 `xml:"total_iops_sec_max_length"`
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
		if disk.IOTune.Max == nil || disk.IOTune.Length == nil {
			return true
		}
	}
	return false
}
