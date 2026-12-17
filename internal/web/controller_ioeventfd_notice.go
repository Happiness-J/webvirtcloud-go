package web

import (
	"encoding/xml"
	"strings"
)

// missingControllerIOEventFD is a controller that names driver ioeventfd but
// does not set it to on or off. A controller without a driver element, or a
// driver that omits ioeventfd, is not marked. The page-per-queue notice is separate
// and does not fill this one. The notice only names the controller and never
// shows or changes the switch.
type missingControllerIOEventFD struct {
	Type  string
	Index string
}

// controllersWithoutIOEventFD lists controllers whose driver element has an
// ioeventfd attribute that is empty or not on or off. Omitting the attribute,
// omitting the driver, or writing on or off is not marked. A page-per-queue switch does
// not count as the event file descriptor switch. A definition that cannot be parsed,
// and a guest with no such controller, are not marked. The result never changes
// the controller and never returns the switch value.
func controllersWithoutIOEventFD(domainXML string) []missingControllerIOEventFD {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Controllers []struct {
				Type   string `xml:"type,attr"`
				Index  string `xml:"index,attr"`
				Driver *struct {
					IOEventFD *string `xml:"ioeventfd,attr"`
				} `xml:"driver"`
			} `xml:"controller"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingControllerIOEventFD
	for _, controller := range domain.Devices.Controllers {
		if controller.Driver == nil || controller.Driver.IOEventFD == nil || onOffAttribute(controller.Driver.IOEventFD) {
			continue
		}
		out = append(out, missingControllerIOEventFD{
			Type:  strings.TrimSpace(controller.Type),
			Index: strings.TrimSpace(controller.Index),
		})
	}
	return out
}
