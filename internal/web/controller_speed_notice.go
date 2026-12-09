package web

import (
	"encoding/xml"
	"strings"
)

// missingControllerSpeed is a PCI controller that already has a target speed
// attribute whose value is blank or not one of the known link rates. The
// controller then has no usable link speed. A controller without a speed
// attribute is not marked. The controller hot-plug notice is separate and is
// not consulted here. The notice only names the controller and never changes
// it.
type missingControllerSpeed struct {
	Type  string
	Index string
}

// controllersWithoutSpeed lists controllers whose type is pci and that set a
// target speed attribute, but whose value is empty or not 2.5, 5, 8, 16, 32,
// or 64. A controller that omits speed is not marked. Other controller types
// are skipped. A hot-plug value does not count as the link speed. A
// definition that cannot be parsed, and a guest with no such controller, are
// not marked. The result never changes the controller.
func controllersWithoutSpeed(domainXML string) []missingControllerSpeed {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Controllers []struct {
				Type   string `xml:"type,attr"`
				Index  string `xml:"index,attr"`
				Target *struct {
					Speed *string `xml:"speed,attr"`
				} `xml:"target"`
			} `xml:"controller"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingControllerSpeed
	for _, controller := range domain.Devices.Controllers {
		if strings.ToLower(strings.TrimSpace(controller.Type)) != "pci" || controller.Target == nil || controller.Target.Speed == nil {
			continue
		}
		if validControllerLinkSpeed(*controller.Target.Speed) {
			continue
		}
		out = append(out, missingControllerSpeed{
			Type:  strings.TrimSpace(controller.Type),
			Index: strings.TrimSpace(controller.Index),
		})
	}
	return out
}

func validControllerLinkSpeed(value string) bool {
	switch strings.TrimSpace(value) {
	case "2.5", "5", "8", "16", "32", "64":
		return true
	default:
		return false
	}
}
