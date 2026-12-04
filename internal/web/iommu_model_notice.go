package web

import (
	"encoding/xml"
	"strings"
)

// iommusWithoutModel reports that a readable definition has at least one
// IOMMU whose model is not one of the known models. Address isolation then
// uses the default model. Whether an IOMMU exists is a separate notice and
// is not consulted here. A guest with no IOMMU is not marked. A definition
// that cannot be parsed is not marked, so a lookup failure is not shown as
// a missing model. The result never changes the device.
func iommusWithoutModel(xmlText string) bool {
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
	if len(parsed.Devices.IOMMUs) == 0 {
		return false
	}
	known := map[string]bool{
		"intel":  true,
		"smmuv3": true,
		"virtio": true,
		"amd":    true,
	}
	for _, iommu := range parsed.Devices.IOMMUs {
		if !known[strings.ToLower(strings.TrimSpace(iommu.Model))] {
			return true
		}
	}
	return false
}
