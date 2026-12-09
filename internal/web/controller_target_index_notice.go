package web

import (
	"encoding/xml"
	"strings"
)

// missingControllerTargetIndex is a PCI controller that already has a target
// index attribute whose value is blank, not an integer, or outside 0 to 255.
// The controller then has no usable target index. A controller without a
// target index attribute is not marked. The controller-index notice is
// separate and is not consulted here. The notice only names the controller
// and never changes it.
type missingControllerTargetIndex struct {
	Type  string
	Index string
}

// controllersWithoutTargetIndex lists controllers whose type is pci and that
// set a target index attribute, but whose value is empty, not an integer, or
// outside 0 to 255. A hexadecimal value in that range is valid. A controller
// that omits the target index is not marked. Other controller types are
// skipped. The controller index attribute does not count as the target index.
// A definition that cannot be parsed, and a guest with no such controller,
// are not marked. The result never changes the controller.
func controllersWithoutTargetIndex(domainXML string) []missingControllerTargetIndex {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Controllers []struct {
				Type   string `xml:"type,attr"`
				Index  string `xml:"index,attr"`
				Target *struct {
					Index *string `xml:"index,attr"`
				} `xml:"target"`
			} `xml:"controller"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingControllerTargetIndex
	for _, controller := range domain.Devices.Controllers {
		if strings.ToLower(strings.TrimSpace(controller.Type)) != "pci" || controller.Target == nil || controller.Target.Index == nil {
			continue
		}
		if validControllerUint8(*controller.Target.Index) {
			continue
		}
		out = append(out, missingControllerTargetIndex{
			Type:  strings.TrimSpace(controller.Type),
			Index: strings.TrimSpace(controller.Index),
		})
	}
	return out
}
