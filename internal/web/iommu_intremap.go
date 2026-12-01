package web

import (
	"encoding/xml"
	"strings"
)

// intelIOMMUWithoutIntremap reports that a readable definition already has an
// intel IOMMU but does not write intremap as on. Left unset, off, or any other
// value, device interrupts can still be remapped in software. A virtio or
// smmuv3 IOMMU, a guest with no IOMMU, and a definition that cannot be parsed
// are not marked, so this stays distinct from whether an IOMMU exists. The
// result never adds or edits a device.
func intelIOMMUWithoutIntremap(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			IOMMUs []struct {
				Model    string `xml:"model,attr"`
				Intremap string `xml:"intremap,attr"`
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
		if strings.ToLower(strings.TrimSpace(item.Intremap)) != "on" {
			return true
		}
	}
	return false
}
