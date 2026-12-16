package web

import (
	"encoding/xml"
	"strings"
)

// missingRNGDriverPacked is an RNG device whose driver packed attribute is
// present but empty or not on or off. The entropy source then has no usable
// driver packed switch. A driver that omits packed is not marked. The RNG
// driver IOMMU notice is separate and is not consulted here. The notice only
// names the model and never changes the device.
type missingRNGDriverPacked struct {
	Model string
}

// rngsWithoutDriverPacked lists RNG devices that fill driver packed without
// on or off. A device that omits packed, and a guest with no RNG device, are
// not marked. A driver IOMMU switch does not count as the packed switch. A
// packed attribute on a nested child, or on another device, is not this
// value. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as an unusable packed switch. The result never
// changes the device and never returns the packed value.
func rngsWithoutDriverPacked(domainXML string) []missingRNGDriverPacked {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			RNGs []struct {
				Model  string `xml:"model,attr"`
				Driver *struct {
					Packed *string `xml:"packed,attr"`
				} `xml:"driver"`
			} `xml:"rng"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingRNGDriverPacked
	for _, device := range domain.Devices.RNGs {
		if device.Driver == nil || device.Driver.Packed == nil || onOffAttribute(device.Driver.Packed) {
			continue
		}
		out = append(out, missingRNGDriverPacked{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
