package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskWriteBytes reports that a readable definition has at least
// one data disk and that disk does not set iotune write_bytes_sec.
// Writes then have no byte ceiling. The combined total_bytes_sec limit,
// the read byte limit, IOPS limits, and the domain IO weight are
// separate notices and are not consulted here. Optical media is not a
// data disk. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as a missing write ceiling. The result
// never changes disks.
func missingDiskWriteBytes(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				IOTune struct {
					WriteBytes *int64 `xml:"write_bytes_sec"`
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
		if disk.IOTune.WriteBytes == nil {
			return true
		}
	}
	return false
}
