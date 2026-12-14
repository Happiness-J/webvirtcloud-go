package web

import (
	"encoding/xml"
	"strings"
)

// missingInputDriverPacked is an input device whose driver packed
// attribute is present but empty or not on or off. The keyboard or
// pointer then has no usable driver packed switch. A driver that omits
// packed is not marked. The input grab policy notice is separate and is
// not consulted here. The notice only names the type and never changes
// the device.
type missingInputDriverPacked struct {
	Type string
}

// inputsWithoutDriverPacked lists input devices that fill driver packed
// without on or off. A device that omits packed, and a guest with no
// input device, are not marked. The input grab policy does not count as
// the packed switch. A packed attribute on a nested child, or on another
// device, is not this value. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as an unusable packed switch.
// The result never changes the device and never returns the packed value.
func inputsWithoutDriverPacked(domainXML string) []missingInputDriverPacked {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Inputs []struct {
				Type   string `xml:"type,attr"`
				Driver *struct {
					Packed *string `xml:"packed,attr"`
				} `xml:"driver"`
			} `xml:"input"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingInputDriverPacked
	for _, device := range domain.Devices.Inputs {
		if device.Driver == nil || device.Driver.Packed == nil || onOffAttribute(device.Driver.Packed) {
			continue
		}
		out = append(out, missingInputDriverPacked{Type: strings.TrimSpace(device.Type)})
	}
	return out
}
