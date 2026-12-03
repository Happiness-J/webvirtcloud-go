package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskReadBurstBytes reports that a readable definition has at
// least one data disk and that disk does not set both iotune
// read_bytes_sec_max and read_bytes_sec_max_length. Short read bursts
// then have no extra byte ceiling. The combined total_bytes_sec_max pair,
// the sustained read_bytes_sec limit, and the write burst pair are
// separate notices and are not consulted here. Optical media is not a
// data disk. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as a missing read burst ceiling. The
// result never changes disks.
func missingDiskReadBurstBytes(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				IOTune struct {
					Max    *int64 `xml:"read_bytes_sec_max"`
					Length *int64 `xml:"read_bytes_sec_max_length"`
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
