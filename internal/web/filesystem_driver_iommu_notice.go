package web

import (
	"encoding/xml"
	"strings"
)

// filesystemsWithoutDriverIOMMU reports that a readable definition has at
// least one filesystem with a driver iommu attribute that is blank or not
// on or off. The shared directory then has no usable driver address
// isolation switch. A driver without an iommu attribute is not marked.
// The driver format is not consulted here. A guest with no filesystem is
// not marked. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an invalid switch. The result never
// changes the filesystem.
func filesystemsWithoutDriverIOMMU(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Filesystems []struct {
				Driver *struct {
					IOMMU *string `xml:"iommu,attr"`
				} `xml:"driver"`
			} `xml:"filesystem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, filesystem := range parsed.Devices.Filesystems {
		if filesystem.Driver == nil || filesystem.Driver.IOMMU == nil {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(*filesystem.Driver.IOMMU)) {
		case "on", "off":
		default:
			return true
		}
	}
	return false
}
