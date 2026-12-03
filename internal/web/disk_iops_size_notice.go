package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskIOPSSize reports that a readable definition has at least
// one data disk and that disk does not set iotune size_iops_sec. Each
// operation is then counted at the default size. The combined IOPS
// ceiling and the burst IOPS pair are separate notices and are not
// consulted here. Optical media is not a data disk. A definition that
// cannot be parsed is not marked, so a lookup failure is not shown as
// a missing IO size. The result never changes disks.
func missingDiskIOPSSize(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				IOTune struct {
					Size *int64 `xml:"size_iops_sec"`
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
		if disk.IOTune.Size == nil {
			return true
		}
	}
	return false
}
