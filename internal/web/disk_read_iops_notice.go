package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskReadIOPS reports that a readable definition has at least
// one data disk and that disk does not set iotune read_iops_sec.
// Reads then have no operation ceiling. The combined total_iops_sec
// limit, the read byte limit, and other throughput notices are
// separate and are not consulted here. Optical media is not a data
// disk. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as a missing read IOPS ceiling. The result
// never changes disks.
func missingDiskReadIOPS(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				IOTune struct {
					ReadIOPS *int64 `xml:"read_iops_sec"`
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
		if disk.IOTune.ReadIOPS == nil {
			return true
		}
	}
	return false
}
