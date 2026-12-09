package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// missingControllerChassisNr is a PCI controller that already has a target
// chassisNr attribute whose value is blank, not an integer, or outside 0
// to 255. The controller then has no usable chassis number. A controller
// without a chassisNr attribute is not marked. The model notice is separate
// and is not consulted here. The notice only names the controller and never
// changes it.
type missingControllerChassisNr struct {
	Type  string
	Index string
}

// controllersWithoutChassisNr lists controllers whose type is pci and that
// set a target chassisNr attribute, but whose value is empty, not an
// integer, or outside 0 to 255. A hexadecimal value in that range is valid.
// A controller that omits chassisNr is not marked. Other controller types
// are skipped. A known model does not count as the chassis number. A
// definition that cannot be parsed, and a guest with no such controller,
// are not marked. The result never changes the controller.
func controllersWithoutChassisNr(domainXML string) []missingControllerChassisNr {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Controllers []struct {
				Type   string `xml:"type,attr"`
				Index  string `xml:"index,attr"`
				Target *struct {
					ChassisNr *string `xml:"chassisNr,attr"`
				} `xml:"target"`
			} `xml:"controller"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingControllerChassisNr
	for _, controller := range domain.Devices.Controllers {
		if strings.ToLower(strings.TrimSpace(controller.Type)) != "pci" || controller.Target == nil || controller.Target.ChassisNr == nil {
			continue
		}
		if validControllerUint8(*controller.Target.ChassisNr) {
			continue
		}
		out = append(out, missingControllerChassisNr{
			Type:  strings.TrimSpace(controller.Type),
			Index: strings.TrimSpace(controller.Index),
		})
	}
	return out
}

// validControllerUint8 reports whether value is a decimal or 0x-prefixed
// hexadecimal integer from 0 through 255, matching the libvirt uint8 type.
func validControllerUint8(value string) bool {
	text := strings.TrimSpace(value)
	base := 10
	if strings.HasPrefix(strings.ToLower(text), "0x") {
		text = text[2:]
		base = 16
		if text == "" {
			return false
		}
	}
	parsed, err := strconv.ParseUint(text, base, 8)
	return err == nil && parsed <= 255
}
