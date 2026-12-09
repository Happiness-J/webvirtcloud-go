package web

import (
	"encoding/xml"
	"strings"
)

// missingControllerWidth is a PCI controller that already has a target width
// attribute whose value is blank or not one of the known link widths. The
// controller then has no usable link width. A controller without a width
// attribute is not marked. The controller port notice is separate and is not
// consulted here. The notice only names the controller and never changes it.
type missingControllerWidth struct {
	Type  string
	Index string
}

// controllersWithoutWidth lists controllers whose type is pci and that set a
// target width attribute, but whose value is empty or not 1, 2, 4, 8, 16, or
// 32. A controller that omits width is not marked. Other controller types are
// skipped. A port value does not count as the link width. A definition that
// cannot be parsed, and a guest with no such controller, are not marked. The
// result never changes the controller.
func controllersWithoutWidth(domainXML string) []missingControllerWidth {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Controllers []struct {
				Type   string `xml:"type,attr"`
				Index  string `xml:"index,attr"`
				Target *struct {
					Width *string `xml:"width,attr"`
				} `xml:"target"`
			} `xml:"controller"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingControllerWidth
	for _, controller := range domain.Devices.Controllers {
		if strings.ToLower(strings.TrimSpace(controller.Type)) != "pci" || controller.Target == nil || controller.Target.Width == nil {
			continue
		}
		if validControllerLinkWidth(*controller.Target.Width) {
			continue
		}
		out = append(out, missingControllerWidth{
			Type:  strings.TrimSpace(controller.Type),
			Index: strings.TrimSpace(controller.Index),
		})
	}
	return out
}

func validControllerLinkWidth(value string) bool {
	switch strings.TrimSpace(value) {
	case "1", "2", "4", "8", "16", "32":
		return true
	default:
		return false
	}
}
