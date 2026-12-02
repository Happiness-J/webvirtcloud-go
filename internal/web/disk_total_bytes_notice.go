package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskTotalBytes reports that a readable definition has at least
// one data disk and that disk does not set iotune total_bytes_sec.
// Combined disk traffic then has no byte ceiling. Read and write byte
// limits, IOPS limits, and the domain IO weight are separate notices and
// are not consulted here. Optical media is not a data disk. A definition
// that cannot be parsed is not marked, so a lookup failure is not shown
// as a missing ceiling. The result never changes disks.
func missingDiskTotalBytes(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				IOTune struct {
					TotalBytes *int64 `xml:"total_bytes_sec"`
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
		if disk.IOTune.TotalBytes == nil {
			return true
		}
	}
	return false
}
