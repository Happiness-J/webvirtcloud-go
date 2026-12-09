package web

import (
	"encoding/xml"
	"strings"
)

// missingControllerChassis is a PCI controller that already has a target
// chassis attribute whose value is blank, not an integer, or outside 0 to
// 255. The controller then has no usable chassis. A controller without a
// chassis attribute is not marked. The chassis-number notice is separate
// and is not consulted here. The notice only names the controller and never
// changes it.
type missingControllerChassis struct {
	Type  string
	Index string
}

// controllersWithoutChassis lists controllers whose type is pci and that
// set a target chassis attribute, but whose value is empty, not an integer,
// or outside 0 to 255. A hexadecimal value in that range is valid. A
// controller that omits chassis is not marked. Other controller types are
// skipped. A chassis number does not count as the chassis. A definition
// that cannot be parsed, and a guest with no such controller, are not
// marked. The result never changes the controller.
func controllersWithoutChassis(domainXML string) []missingControllerChassis {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Controllers []struct {
				Type   string `xml:"type,attr"`
				Index  string `xml:"index,attr"`
				Target *struct {
					Chassis *string `xml:"chassis,attr"`
				} `xml:"target"`
			} `xml:"controller"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingControllerChassis
	for _, controller := range domain.Devices.Controllers {
		if strings.ToLower(strings.TrimSpace(controller.Type)) != "pci" || controller.Target == nil || controller.Target.Chassis == nil {
			continue
		}
		if validControllerUint8(*controller.Target.Chassis) {
			continue
		}
		out = append(out, missingControllerChassis{
			Type:  strings.TrimSpace(controller.Type),
			Index: strings.TrimSpace(controller.Index),
		})
	}
	return out
}
