package web

import (
	"encoding/xml"
	"strings"
)

// missingInputDriverPagePerVQ is an input device whose driver page_per_vq
// attribute is present but empty or not on or off. The keyboard or pointer
// then has no usable per-queue paging switch. A driver that omits
// page_per_vq is not marked. The input grab policy notice is separate and
// is not consulted here. The notice only names the type and never changes
// the device.
type missingInputDriverPagePerVQ struct {
	Type string
}

// inputsWithoutDriverPagePerVQ lists input devices that fill driver
// page_per_vq without on or off. A device that omits page_per_vq, and a
// guest with no input device, are not marked. The input grab policy does
// not count as the per-queue paging switch. A page_per_vq attribute on a
// nested child, or on another device, is not this value. A definition that
// cannot be parsed is not marked, so a lookup failure is not shown as an
// unusable switch. The result never changes the device and never returns
// the page_per_vq value.
func inputsWithoutDriverPagePerVQ(domainXML string) []missingInputDriverPagePerVQ {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Inputs []struct {
				Type   string `xml:"type,attr"`
				Driver *struct {
					PagePerVQ *string `xml:"page_per_vq,attr"`
				} `xml:"driver"`
			} `xml:"input"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingInputDriverPagePerVQ
	for _, device := range domain.Devices.Inputs {
		if device.Driver == nil || device.Driver.PagePerVQ == nil || onOffAttribute(device.Driver.PagePerVQ) {
			continue
		}
		out = append(out, missingInputDriverPagePerVQ{Type: strings.TrimSpace(device.Type)})
	}
	return out
}
