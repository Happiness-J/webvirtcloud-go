package web

import (
	"encoding/xml"
	"strings"
)

// missingIOMMUPciBus is an IOMMU whose driver pciBus attribute is present
// but empty or not a non-negative integer. Address isolation then has no
// usable PCI bus number. A driver that omits pciBus is not marked. The
// IOMMU address width notice is separate and is not consulted here. The
// notice only names the model and never changes the device.
type missingIOMMUPciBus struct {
	Model string
}

// iommusWithoutPciBus lists IOMMUs that fill driver pciBus without a
// non-negative integer. A device that omits pciBus, and a guest with no
// IOMMU, are not marked. An address width does not count as the bus. A
// pciBus attribute on a nested child, or on another device, is not this
// value. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as an unusable bus. The result never changes the
// device and never returns the pciBus value.
func iommusWithoutPciBus(domainXML string) []missingIOMMUPciBus {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			IOMMUs []struct {
				Model  string `xml:"model,attr"`
				Driver *struct {
					PciBus *string `xml:"pciBus,attr"`
				} `xml:"driver"`
			} `xml:"iommu"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingIOMMUPciBus
	for _, device := range domain.Devices.IOMMUs {
		if device.Driver == nil || device.Driver.PciBus == nil || nonNegativeIntegerAttr(device.Driver.PciBus) {
			continue
		}
		out = append(out, missingIOMMUPciBus{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
