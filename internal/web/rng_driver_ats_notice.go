package web

import (
	"encoding/xml"
	"strings"
)

// missingRNGDriverATS is an RNG device whose driver ats attribute is
// present but empty or not on or off. The entropy source then has no usable
// driver address translation switch. A driver that omits ats is not marked.
// The RNG driver IOMMU notice is separate and is not consulted here. The
// notice only names the model and never changes the device.
type missingRNGDriverATS struct {
	Model string
}

// rngsWithoutDriverATS lists RNG devices that fill driver ats without on or
// off. A device that omits ats, and a guest with no RNG device, are not
// marked. A driver IOMMU switch does not count as the address translation
// switch. An ats attribute on a nested child, or on another device, is not
// this value. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as an unusable address translation switch. The result
// never changes the device and never returns the ats value.
func rngsWithoutDriverATS(domainXML string) []missingRNGDriverATS {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			RNGs []struct {
				Model  string `xml:"model,attr"`
				Driver *struct {
					ATS *string `xml:"ats,attr"`
				} `xml:"driver"`
			} `xml:"rng"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingRNGDriverATS
	for _, device := range domain.Devices.RNGs {
		if device.Driver == nil || device.Driver.ATS == nil || onOffAttribute(device.Driver.ATS) {
			continue
		}
		out = append(out, missingRNGDriverATS{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
