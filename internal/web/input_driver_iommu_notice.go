package web

import (
	"encoding/xml"
	"strings"
)

// missingInputDriverIOMMU is an input device whose driver iommu attribute
// is present but empty or not on or off. The keyboard or pointer then has
// no usable driver IOMMU switch. A driver that omits iommu is not marked.
// The input grab toggle notice is separate and is not consulted here. The
// notice only names the type and never changes the device.
type missingInputDriverIOMMU struct {
	Type string
}

// inputsWithoutDriverIOMMU lists input devices that fill driver iommu
// without on or off. A device that omits iommu, and a guest with no input
// device, are not marked. A grab toggle does not count as the IOMMU
// switch. An iommu attribute on a nested child, or on another device, is
// not this value. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an unusable IOMMU switch. The result
// never changes the device and never returns the iommu value.
func inputsWithoutDriverIOMMU(domainXML string) []missingInputDriverIOMMU {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Inputs []struct {
				Type   string `xml:"type,attr"`
				Driver *struct {
					IOMMU *string `xml:"iommu,attr"`
				} `xml:"driver"`
			} `xml:"input"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingInputDriverIOMMU
	for _, device := range domain.Devices.Inputs {
		if device.Driver == nil || device.Driver.IOMMU == nil || onOffAttribute(device.Driver.IOMMU) {
			continue
		}
		out = append(out, missingInputDriverIOMMU{Type: strings.TrimSpace(device.Type)})
	}
	return out
}
