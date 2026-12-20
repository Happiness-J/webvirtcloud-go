package web

import (
	"encoding/xml"
	"strings"
)

// missingSoundDriverIOMMU is a sound device whose driver iommu attribute is
// present but empty or not on or off. The card then has no usable driver
// IOMMU switch. A driver that omits iommu is not marked. The sound audio
// backend notice is separate and is not consulted here. The notice only names
// the model and never changes the card.
type missingSoundDriverIOMMU struct {
	Model string
}

// soundsWithoutDriverIOMMU lists sound devices that fill driver iommu without
// on or off. A device that omits iommu, and a guest with no sound device, are
// not marked. An audio backend does not count as the IOMMU switch. An iommu
// attribute on a nested child, or on another device, is not this value. A
// definition that cannot be parsed is not marked, so a lookup failure is not
// shown as an unusable IOMMU switch. The result never changes the card and
// never returns the iommu value.
func soundsWithoutDriverIOMMU(domainXML string) []missingSoundDriverIOMMU {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Sounds []struct {
				Model  string `xml:"model,attr"`
				Driver *struct {
					IOMMU *string `xml:"iommu,attr"`
				} `xml:"driver"`
			} `xml:"sound"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingSoundDriverIOMMU
	for _, device := range domain.Devices.Sounds {
		if device.Driver == nil || device.Driver.IOMMU == nil || onOffAttribute(device.Driver.IOMMU) {
			continue
		}
		out = append(out, missingSoundDriverIOMMU{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
