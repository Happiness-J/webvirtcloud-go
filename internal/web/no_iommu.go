package web

import (
	"encoding/xml"
	"strings"
)

// missingIOMMU reports that a readable definition has no guest IOMMU device.
// PCI passthrough needs that device; this check only names its absence and
// never adds an IOMMU or attaches a host device. A definition that cannot be
// parsed is not marked, so a lookup failure is not shown as a missing device.
func missingIOMMU(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			IOMMUs []struct {
				Model string `xml:"model,attr"`
			} `xml:"iommu"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	return len(parsed.Devices.IOMMUs) == 0
}
