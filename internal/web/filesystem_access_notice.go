package web

import (
	"encoding/xml"
	"strings"
)

// filesystemsWithoutAccess reports that a readable definition has at least
// one filesystem whose accessmode is not one of the known modes. The shared
// directory then uses the default access mode. The filesystem type and
// target are separate notices and are not consulted here. A guest with no
// filesystem is not marked. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as a missing access mode. The
// result never changes the device.
func filesystemsWithoutAccess(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Filesystems []struct {
				AccessMode string `xml:"accessmode,attr"`
				Type       string `xml:"type,attr"`
				Target     struct {
					Dir string `xml:"dir,attr"`
				} `xml:"target"`
			} `xml:"filesystem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Filesystems) == 0 {
		return false
	}
	known := map[string]bool{"passthrough": true, "mapped": true, "squash": true}
	for _, filesystem := range parsed.Devices.Filesystems {
		if !known[strings.ToLower(strings.TrimSpace(filesystem.AccessMode))] {
			return true
		}
	}
	return false
}
