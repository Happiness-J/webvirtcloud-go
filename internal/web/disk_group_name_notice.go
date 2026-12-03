package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskGroupName reports that a readable definition has at least
// one data disk and that disk does not set iotune group_name. Multiple
// disks then keep separate limits. The combined throughput ceiling and
// the block IO weight are separate notices and are not consulted here.
// Optical media is not a data disk. A definition that cannot be parsed
// is not marked, so a lookup failure is not shown as a missing limit
// group. The result never changes disks.
func missingDiskGroupName(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				IOTune struct {
					Group *string `xml:"group_name"`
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
		if disk.IOTune.Group == nil || strings.TrimSpace(*disk.IOTune.Group) == "" {
			return true
		}
	}
	return false
}
