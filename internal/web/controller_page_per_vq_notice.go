package web

import (
	"encoding/xml"
	"strings"
)

// missingControllerPagePerVQ is a controller that names driver page_per_vq but
// does not set it to on or off. A controller without a driver element, or a
// driver that omits page_per_vq, is not marked. The packed notice is separate
// and does not fill this one. The notice only names the controller and never
// shows or changes the switch.
type missingControllerPagePerVQ struct {
	Type  string
	Index string
}

// controllersWithoutPagePerVQ lists controllers whose driver element has a
// page_per_vq attribute that is empty or not on or off. Omitting the attribute,
// omitting the driver, or writing on or off is not marked. A packed switch does
// not count as the page-per-queue switch. A definition that cannot be parsed,
// and a guest with no such controller, are not marked. The result never changes
// the controller and never returns the switch value.
func controllersWithoutPagePerVQ(domainXML string) []missingControllerPagePerVQ {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Controllers []struct {
				Type   string `xml:"type,attr"`
				Index  string `xml:"index,attr"`
				Driver *struct {
					PagePerVQ *string `xml:"page_per_vq,attr"`
				} `xml:"driver"`
			} `xml:"controller"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingControllerPagePerVQ
	for _, controller := range domain.Devices.Controllers {
		if controller.Driver == nil || controller.Driver.PagePerVQ == nil || onOffAttribute(controller.Driver.PagePerVQ) {
			continue
		}
		out = append(out, missingControllerPagePerVQ{
			Type:  strings.TrimSpace(controller.Type),
			Index: strings.TrimSpace(controller.Index),
		})
	}
	return out
}
