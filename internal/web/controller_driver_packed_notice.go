package web

import (
	"encoding/xml"
	"strings"
)

// missingControllerDriverPacked is a controller that names driver packed but
// does not set it to on or off. A controller without a driver element, or a
// driver that omits packed, is not marked. The address translation notice is
// separate and does not fill this one. The notice only names the controller
// and never shows or changes the switch.
type missingControllerDriverPacked struct {
	Type  string
	Index string
}

// controllersWithoutDriverPacked lists controllers whose driver element has a
// packed attribute that is empty or not on or off. Omitting the attribute,
// omitting the driver, or writing on or off is not marked. An ATS switch does
// not count as the packed switch. A definition that cannot be parsed, and a
// guest with no such controller, are not marked. The result never changes the
// controller and never returns the switch value.
func controllersWithoutDriverPacked(domainXML string) []missingControllerDriverPacked {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Controllers []struct {
				Type   string `xml:"type,attr"`
				Index  string `xml:"index,attr"`
				Driver *struct {
					Packed *string `xml:"packed,attr"`
				} `xml:"driver"`
			} `xml:"controller"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingControllerDriverPacked
	for _, controller := range domain.Devices.Controllers {
		if controller.Driver == nil || controller.Driver.Packed == nil || onOffAttribute(controller.Driver.Packed) {
			continue
		}
		out = append(out, missingControllerDriverPacked{
			Type:  strings.TrimSpace(controller.Type),
			Index: strings.TrimSpace(controller.Index),
		})
	}
	return out
}
