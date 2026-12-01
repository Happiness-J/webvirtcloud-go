package web

import (
	"encoding/xml"
	"strings"
)

// intelIOMMUWithoutAddressWidth reports that a readable definition already
// has an intel IOMMU but does not fill in aw_bits. Left unset or blank, the
// guest address width stays at the default. A virtio or smmuv3 IOMMU, a guest
// with no IOMMU, and a definition that cannot be parsed are not marked, so
// this stays distinct from whether an IOMMU exists and whether caching mode
// is on. The result never adds or edits a device.
func intelIOMMUWithoutAddressWidth(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			IOMMUs []struct {
				Model  string `xml:"model,attr"`
				AWBits string `xml:"aw_bits,attr"`
			} `xml:"iommu"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, item := range parsed.Devices.IOMMUs {
		if strings.ToLower(strings.TrimSpace(item.Model)) != "intel" {
			continue
		}
		if strings.TrimSpace(item.AWBits) == "" {
			return true
		}
	}
	return false
}
