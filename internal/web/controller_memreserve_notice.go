package web

import (
	"encoding/xml"
	"strings"
)

// missingControllerMemReserve is a PCI controller that already has a target
// memReserve attribute whose value is blank or not a non-negative integer.
// The controller then has no usable reserved memory. A controller without a
// memReserve attribute is not marked. The PCI-hole notice is separate and is
// not consulted here. The notice only names the controller and never changes
// it.
type missingControllerMemReserve struct {
	Type  string
	Index string
}

// controllersWithoutMemReserve lists controllers whose type is pci and that
// set a target memReserve attribute, but whose value is empty or not a
// non-negative integer. A controller that omits memReserve is not marked.
// Other controller types are skipped. A PCI hole does not count as reserved
// memory. A definition that cannot be parsed, and a guest with no such
// controller, are not marked. The result never changes the controller.
func controllersWithoutMemReserve(domainXML string) []missingControllerMemReserve {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Controllers []struct {
				Type   string `xml:"type,attr"`
				Index  string `xml:"index,attr"`
				Target *struct {
					MemReserve *string `xml:"memReserve,attr"`
				} `xml:"target"`
			} `xml:"controller"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingControllerMemReserve
	for _, controller := range domain.Devices.Controllers {
		if strings.ToLower(strings.TrimSpace(controller.Type)) != "pci" || controller.Target == nil || controller.Target.MemReserve == nil {
			continue
		}
		if validNonNegativeInteger(*controller.Target.MemReserve) {
			continue
		}
		out = append(out, missingControllerMemReserve{
			Type:  strings.TrimSpace(controller.Type),
			Index: strings.TrimSpace(controller.Index),
		})
	}
	return out
}
