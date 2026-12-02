package web

import (
	"encoding/xml"
	"strings"
)

// intelIOMMUWithoutPassthrough reports that a readable definition already has
// an intel IOMMU but does not write passthrough as on. Left unset, blank,
// off, or any other value, assigned devices may still skip passthrough mode.
// A virtio or smmuv3 IOMMU, a guest with no IOMMU, and a definition that
// cannot be parsed are not marked, so this stays distinct from whether an
// IOMMU exists and whether address translation is on. The result never adds
// or edits a device.
func intelIOMMUWithoutPassthrough(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			IOMMUs []struct {
				Model       string `xml:"model,attr"`
				Passthrough string `xml:"passthrough,attr"`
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
		if strings.ToLower(strings.TrimSpace(item.Passthrough)) != "on" {
			return true
		}
	}
	return false
}
