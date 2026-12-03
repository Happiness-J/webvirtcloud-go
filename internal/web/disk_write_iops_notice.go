package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskWriteIOPS reports that a readable definition has at least
// one data disk and that disk does not set iotune write_iops_sec.
// Writes then have no operation ceiling. The combined total_iops_sec
// limit, the read IOPS limit, and the write byte limit are separate
// and are not consulted here. Optical media is not a data disk. A
// definition that cannot be parsed is not marked, so a lookup failure
// is not shown as a missing write IOPS ceiling. The result never
// changes disks.
func missingDiskWriteIOPS(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				IOTune struct {
					WriteIOPS *int64 `xml:"write_iops_sec"`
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
		if disk.IOTune.WriteIOPS == nil {
			return true
		}
	}
	return false
}
