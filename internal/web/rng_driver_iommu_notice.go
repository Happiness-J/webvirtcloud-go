package web

import (
	"encoding/xml"
	"strings"
)

// missingRNGDriverIOMMU is an RNG device whose driver iommu attribute is
// present but empty or not on or off. The entropy source then has no usable
// driver IOMMU switch. A driver that omits iommu is not marked. The RNG model
// notice is separate and is not consulted here. The notice only names the
// model and never changes the device.
type missingRNGDriverIOMMU struct {
	Model string
}

// rngsWithoutDriverIOMMU lists RNG devices that fill driver iommu without on
// or off. A device that omits iommu, and a guest with no RNG device, are not
// marked. A known model does not count as the IOMMU switch. An iommu
// attribute on a nested child, or on another device, is not this value. A
// definition that cannot be parsed is not marked, so a lookup failure is not
// shown as an unusable IOMMU switch. The result never changes the device and
// never returns the iommu value.
func rngsWithoutDriverIOMMU(domainXML string) []missingRNGDriverIOMMU {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			RNGs []struct {
				Model  string `xml:"model,attr"`
				Driver *struct {
					IOMMU *string `xml:"iommu,attr"`
				} `xml:"driver"`
			} `xml:"rng"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingRNGDriverIOMMU
	for _, device := range domain.Devices.RNGs {
		if device.Driver == nil || device.Driver.IOMMU == nil || onOffAttribute(device.Driver.IOMMU) {
			continue
		}
		out = append(out, missingRNGDriverIOMMU{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
