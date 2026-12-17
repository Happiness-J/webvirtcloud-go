package web

import (
	"encoding/xml"
	"strings"
)

// missingControllerDriverATS is a controller that names driver ats but
// does not set it to on or off. A controller without a driver element, or a
// driver that omits ats, is not marked. The IOMMU notice is separate
// and does not fill this one. The notice only names the controller and never
// shows or changes the switch.
type missingControllerDriverATS struct {
	Type  string
	Index string
}

// controllersWithoutDriverATS lists controllers whose driver element has an
// ats attribute that is empty or not on or off. Omitting the attribute,
// omitting the driver, or writing on or off is not marked. An IOMMU switch does
// not count as the ATS switch. A definition that cannot be parsed, and a
// guest with no such controller, are not marked. The result never changes the
// controller and never returns the switch value.
func controllersWithoutDriverATS(domainXML string) []missingControllerDriverATS {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Controllers []struct {
				Type   string `xml:"type,attr"`
				Index  string `xml:"index,attr"`
				Driver *struct {
					ATS *string `xml:"ats,attr"`
				} `xml:"driver"`
			} `xml:"controller"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingControllerDriverATS
	for _, controller := range domain.Devices.Controllers {
		if controller.Driver == nil || controller.Driver.ATS == nil || onOffAttribute(controller.Driver.ATS) {
			continue
		}
		out = append(out, missingControllerDriverATS{
			Type:  strings.TrimSpace(controller.Type),
			Index: strings.TrimSpace(controller.Index),
		})
	}
	return out
}
