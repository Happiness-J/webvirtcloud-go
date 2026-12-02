package web

import (
	"encoding/xml"
	"strings"
)

// intelIOMMUWithoutXTSUP reports that a readable definition already has an
// intel IOMMU but does not write xtsup as on. Left unset, blank, off, or any
// other value, the guest may still skip extended page tables. A virtio or
// smmuv3 IOMMU, a guest with no IOMMU, and a definition that cannot be parsed
// are not marked, so this stays distinct from whether an IOMMU exists, whether
// an address width is stated, and whether the device IOTLB is on. The result
// never adds or edits a device.
func intelIOMMUWithoutXTSUP(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			IOMMUs []struct {
				Model string `xml:"model,attr"`
				XTSUP string `xml:"xtsup,attr"`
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
		if strings.ToLower(strings.TrimSpace(item.XTSUP)) != "on" {
			return true
		}
	}
	return false
}
