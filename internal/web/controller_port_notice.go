package web

import (
	"encoding/xml"
	"strings"
)

// missingControllerPort is a PCI controller that already has a target port
// attribute whose value is blank, not an integer, or outside 0 to 255. The
// controller then has no usable port. A controller without a port attribute
// is not marked. The controller-bus notice is separate and is not consulted
// here. The notice only names the controller and never changes it.
type missingControllerPort struct {
	Type  string
	Index string
}

// controllersWithoutPort lists controllers whose type is pci and that set a
// target port attribute, but whose value is empty, not an integer, or
// outside 0 to 255. A hexadecimal value in that range is valid. A controller
// that omits port is not marked. Other controller types are skipped. A bus
// number does not count as the port. A definition that cannot be parsed, and
// a guest with no such controller, are not marked. The result never changes
// the controller.
func controllersWithoutPort(domainXML string) []missingControllerPort {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Controllers []struct {
				Type   string `xml:"type,attr"`
				Index  string `xml:"index,attr"`
				Target *struct {
					Port *string `xml:"port,attr"`
				} `xml:"target"`
			} `xml:"controller"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingControllerPort
	for _, controller := range domain.Devices.Controllers {
		if strings.ToLower(strings.TrimSpace(controller.Type)) != "pci" || controller.Target == nil || controller.Target.Port == nil {
			continue
		}
		if validControllerUint8(*controller.Target.Port) {
			continue
		}
		out = append(out, missingControllerPort{
			Type:  strings.TrimSpace(controller.Type),
			Index: strings.TrimSpace(controller.Index),
		})
	}
	return out
}
