package web

import (
	"encoding/xml"
	"strings"
)

// missingInputDriverATS is an input device whose driver ats attribute is
// present but empty or not on or off. The keyboard or pointer then has no
// usable driver address translation switch. A driver that omits ats is
// not marked. The input driver IOMMU notice is separate and is not
// consulted here. The notice only names the type and never changes the
// device.
type missingInputDriverATS struct {
	Type string
}

// inputsWithoutDriverATS lists input devices that fill driver ats without
// on or off. A device that omits ats, and a guest with no input device,
// are not marked. A driver IOMMU switch does not count as the address
// translation switch. An ats attribute on a nested child, or on another
// device, is not this value. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as an unusable address
// translation switch. The result never changes the device and never
// returns the ats value.
func inputsWithoutDriverATS(domainXML string) []missingInputDriverATS {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Inputs []struct {
				Type   string `xml:"type,attr"`
				Driver *struct {
					ATS *string `xml:"ats,attr"`
				} `xml:"driver"`
			} `xml:"input"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingInputDriverATS
	for _, device := range domain.Devices.Inputs {
		if device.Driver == nil || device.Driver.ATS == nil || onOffAttribute(device.Driver.ATS) {
			continue
		}
		out = append(out, missingInputDriverATS{Type: strings.TrimSpace(device.Type)})
	}
	return out
}
