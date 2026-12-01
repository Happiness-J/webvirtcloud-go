package web

import (
	"encoding/xml"
	"strings"
)

// intelIOMMUWithoutIOTLB reports that a readable definition already has an
// intel IOMMU but does not write iotlb as on. Left unset, off, or any other
// value, assigned devices can still skip caching address translations. A
// virtio or smmuv3 IOMMU, a guest with no IOMMU, and a definition that cannot
// be parsed are not marked, so this stays distinct from whether an IOMMU
// exists, whether interrupt remapping is on, and whether caching mode is on.
// The result never adds or edits a device.
func intelIOMMUWithoutIOTLB(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			IOMMUs []struct {
				Model string `xml:"model,attr"`
				IOTLB string `xml:"iotlb,attr"`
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
		if strings.ToLower(strings.TrimSpace(item.IOTLB)) != "on" {
			return true
		}
	}
	return false
}
