package web

import (
	"encoding/xml"
	"strings"
)

// intelIOMMUWithoutEIM reports that a readable definition already has an
// intel IOMMU but does not write eim as on. Left unset, off, or any other
// value, x2APIC interrupts can still fail to remap. A virtio or smmuv3 IOMMU,
// a guest with no IOMMU, and a definition that cannot be parsed are not
// marked, so this stays distinct from whether an IOMMU exists and whether
// interrupt remapping is on. The result never adds or edits a device.
func intelIOMMUWithoutEIM(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			IOMMUs []struct {
				Model string `xml:"model,attr"`
				EIM   string `xml:"eim,attr"`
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
		if strings.ToLower(strings.TrimSpace(item.EIM)) != "on" {
			return true
		}
	}
	return false
}
