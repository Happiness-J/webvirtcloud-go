package web

import (
	"encoding/xml"
	"strings"
)

// missingVsockDriverATS is a vsock device whose driver ats attribute is
// present but empty or not on or off. The socket then has no usable address
// translation switch. A driver that omits ats is not marked. The guest socket
// driver IOMMU notice is separate and is not consulted here. The notice only
// names the device and never changes it.
type missingVsockDriverATS struct {
	Label string
}

// vsocksWithoutDriverATS lists vsock devices that fill driver ats without
// on or off. A device that omits ats, and a guest with no vsock, are not
// marked. A known driver IOMMU switch does not count as address translation.
// An ats attribute on a nested child, or on another device, is not this
// value. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as an unusable address translation switch. The result
// never changes the device and never returns the ats value.
func vsocksWithoutDriverATS(domainXML string) []missingVsockDriverATS {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			VSocks []struct {
				Driver *struct {
					ATS *string `xml:"ats,attr"`
				} `xml:"driver"`
			} `xml:"vsock"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingVsockDriverATS
	for _, device := range domain.Devices.VSocks {
		if device.Driver == nil || device.Driver.ATS == nil || onOffAttribute(device.Driver.ATS) {
			continue
		}
		out = append(out, missingVsockDriverATS{})
	}
	return out
}
