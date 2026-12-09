package web

import (
	"encoding/xml"
	"strings"
)

// missingControllerBusNr is a PCI controller that already has a target
// busNr attribute whose value is blank, not an integer, or outside 0 to
// 255. The controller then has no usable bus number. A controller without a
// busNr attribute is not marked. The controller-index notice is separate
// and is not consulted here. The notice only names the controller and never
// changes it.
type missingControllerBusNr struct {
	Type  string
	Index string
}

// controllersWithoutBusNr lists controllers whose type is pci and that set
// a target busNr attribute, but whose value is empty, not an integer, or
// outside 0 to 255. A hexadecimal value in that range is valid. A
// controller that omits busNr is not marked. Other controller types are
// skipped. A controller index does not count as the bus number. A
// definition that cannot be parsed, and a guest with no such controller,
// are not marked. The result never changes the controller.
func controllersWithoutBusNr(domainXML string) []missingControllerBusNr {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Controllers []struct {
				Type   string `xml:"type,attr"`
				Index  string `xml:"index,attr"`
				Target *struct {
					BusNr *string `xml:"busNr,attr"`
				} `xml:"target"`
			} `xml:"controller"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingControllerBusNr
	for _, controller := range domain.Devices.Controllers {
		if strings.ToLower(strings.TrimSpace(controller.Type)) != "pci" || controller.Target == nil || controller.Target.BusNr == nil {
			continue
		}
		if validControllerUint8(*controller.Target.BusNr) {
			continue
		}
		out = append(out, missingControllerBusNr{
			Type:  strings.TrimSpace(controller.Type),
			Index: strings.TrimSpace(controller.Index),
		})
	}
	return out
}
