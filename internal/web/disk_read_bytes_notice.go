package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskReadBytes reports that a readable definition has at least
// one data disk and that disk does not set iotune read_bytes_sec.
// Reads then have no byte ceiling. The combined total_bytes_sec limit,
// the write byte limit, IOPS limits, and the domain IO weight are
// separate notices and are not consulted here. Optical media is not a
// data disk. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as a missing read ceiling. The result
// never changes disks.
func missingDiskReadBytes(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				IOTune struct {
					ReadBytes *int64 `xml:"read_bytes_sec"`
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
		if disk.IOTune.ReadBytes == nil {
			return true
		}
	}
	return false
}
