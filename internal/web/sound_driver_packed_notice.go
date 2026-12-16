package web

import (
	"encoding/xml"
	"strings"
)

// missingSoundDriverPacked is a sound device whose driver packed attribute is
// present but empty or not on or off. The card then has no usable driver
// packed switch. A driver that omits packed is not marked. The
// sound driver IOMMU notice is separate and is not consulted here. The
// notice only names the model and never changes the card.
type missingSoundDriverPacked struct {
	Model string
}

// soundsWithoutDriverPacked lists sound devices that fill driver packed without
// on or off. A device that omits packed, and a guest with no sound device, are
// not marked. A driver IOMMU switch does not count as the packed switch. A
// packed attribute on a nested child, or on another device, is not this
// value. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as an unusable packed switch.
// The result never changes the card and never returns the packed value.
func soundsWithoutDriverPacked(domainXML string) []missingSoundDriverPacked {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Sounds []struct {
				Model  string `xml:"model,attr"`
				Driver *struct {
					Packed *string `xml:"packed,attr"`
				} `xml:"driver"`
			} `xml:"sound"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingSoundDriverPacked
	for _, device := range domain.Devices.Sounds {
		if device.Driver == nil || device.Driver.Packed == nil || onOffAttribute(device.Driver.Packed) {
			continue
		}
		out = append(out, missingSoundDriverPacked{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
