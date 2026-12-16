package web

import (
	"encoding/xml"
	"strings"
)

// missingVsockDriverPacked is a vsock device whose driver packed attribute
// is present but empty or not on or off. The socket then has no usable
// driver packed switch. A driver that omits packed is not marked. The guest
// socket driver address translation notice is separate and is not consulted
// here. The notice only names the device and never changes it.
type missingVsockDriverPacked struct {
	Label string
}

// vsocksWithoutDriverPacked lists vsock devices that fill driver packed
// without on or off. A device that omits packed, and a guest with no vsock,
// are not marked. A known driver address translation switch does not count
// as the packed switch. A packed attribute on a nested child, or on another
// device, is not this value. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as an unusable packed switch.
// The result never changes the device and never returns the packed value.
func vsocksWithoutDriverPacked(domainXML string) []missingVsockDriverPacked {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			VSocks []struct {
				Driver *struct {
					Packed *string `xml:"packed,attr"`
				} `xml:"driver"`
			} `xml:"vsock"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingVsockDriverPacked
	for _, device := range domain.Devices.VSocks {
		if device.Driver == nil || device.Driver.Packed == nil || onOffAttribute(device.Driver.Packed) {
			continue
		}
		out = append(out, missingVsockDriverPacked{})
	}
	return out
}
