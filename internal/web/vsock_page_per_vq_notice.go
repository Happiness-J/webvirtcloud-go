package web

import (
	"encoding/xml"
	"strings"
)

// missingVsockPagePerVQ is a vsock device whose driver page_per_vq attribute
// is present but empty or not on or off. The socket then has no usable
// page-per-queue switch. A driver that omits page_per_vq is not marked. The
// guest socket driver address translation notice is separate and is not
// consulted here. The notice only names the device and never changes it.
type missingVsockPagePerVQ struct {
	Label string
}

// vsocksWithoutPagePerVQ lists vsock devices that fill driver page_per_vq
// without on or off. A device that omits page_per_vq, and a guest with no
// vsock, are not marked. A known driver address translation switch does not
// count as the page-per-queue switch. A page_per_vq attribute on a nested
// child, or on another device, is not this value. A definition that cannot
// be parsed is not marked, so a lookup failure is not shown as an unusable
// page-per-queue switch. The result never changes the device and never
// returns the page_per_vq value.
func vsocksWithoutPagePerVQ(domainXML string) []missingVsockPagePerVQ {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			VSocks []struct {
				Driver *struct {
					PagePerVQ *string `xml:"page_per_vq,attr"`
				} `xml:"driver"`
			} `xml:"vsock"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingVsockPagePerVQ
	for _, device := range domain.Devices.VSocks {
		if device.Driver == nil || device.Driver.PagePerVQ == nil || onOffAttribute(device.Driver.PagePerVQ) {
			continue
		}
		out = append(out, missingVsockPagePerVQ{})
	}
	return out
}
