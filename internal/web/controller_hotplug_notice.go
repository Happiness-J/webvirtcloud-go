package web

import (
	"encoding/xml"
	"strings"
)

// missingControllerHotplug is a PCI controller that already has a target
// hotplug attribute whose value is blank or neither on nor off. The
// controller then has no usable hot-plug switch. A controller without a
// hotplug attribute is not marked. The controller-model notice is separate
// and is not consulted here. The notice only names the controller and never
// changes it.
type missingControllerHotplug struct {
	Type  string
	Index string
}

// controllersWithoutHotplug lists controllers whose type is pci and that set
// a target hotplug attribute, but whose value is empty or neither on nor
// off. A controller that omits hotplug is not marked. Other controller types
// are skipped. A model does not count as the hot-plug switch. A definition
// that cannot be parsed, and a guest with no such controller, are not
// marked. The result never changes the controller.
func controllersWithoutHotplug(domainXML string) []missingControllerHotplug {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Controllers []struct {
				Type   string `xml:"type,attr"`
				Index  string `xml:"index,attr"`
				Target *struct {
					Hotplug *string `xml:"hotplug,attr"`
				} `xml:"target"`
			} `xml:"controller"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingControllerHotplug
	for _, controller := range domain.Devices.Controllers {
		if strings.ToLower(strings.TrimSpace(controller.Type)) != "pci" || controller.Target == nil || controller.Target.Hotplug == nil {
			continue
		}
		value := strings.ToLower(strings.TrimSpace(*controller.Target.Hotplug))
		if value == "on" || value == "off" {
			continue
		}
		out = append(out, missingControllerHotplug{
			Type:  strings.TrimSpace(controller.Type),
			Index: strings.TrimSpace(controller.Index),
		})
	}
	return out
}
