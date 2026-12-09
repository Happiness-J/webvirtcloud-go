package web

import (
	"encoding/xml"
	"strings"
)

// filesystemsWithoutDriverATS reports that a readable definition has at
// least one filesystem with a driver ats attribute that is blank or not
// on or off. The shared directory then has no usable driver address
// translation switch. A driver without an ats attribute is not marked.
// The driver IOMMU switch is not consulted here. A guest with no filesystem
// is not marked. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an invalid switch. The result never
// changes the filesystem.
func filesystemsWithoutDriverATS(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Filesystems []struct {
				Driver *struct {
					ATS *string `xml:"ats,attr"`
				} `xml:"driver"`
			} `xml:"filesystem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, filesystem := range parsed.Devices.Filesystems {
		if filesystem.Driver == nil || filesystem.Driver.ATS == nil {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(*filesystem.Driver.ATS)) {
		case "on", "off":
		default:
			return true
		}
	}
	return false
}
