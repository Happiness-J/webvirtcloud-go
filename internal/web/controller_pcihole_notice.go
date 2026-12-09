package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// missingControllerPCIHole is a PCI controller that already has a pcihole64
// element whose size is blank or not a positive integer. The controller then
// has no usable 64-bit hole. A controller without a pcihole64 element is not
// marked. The model notice is separate and is not consulted here. The notice
// only names the controller and never changes it.
type missingControllerPCIHole struct {
	Type  string
	Index string
}

// controllersWithoutPCIHole lists controllers whose type is pci and that set
// a pcihole64 element, but whose size is empty or not a positive whole
// number. A controller that omits pcihole64 is not marked. Other controller
// types are skipped. A known model does not count as the hole size. A
// definition that cannot be parsed, and a guest with no such controller, are
// not marked. The result never changes the controller.
func controllersWithoutPCIHole(domainXML string) []missingControllerPCIHole {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Controllers []struct {
				Type      string `xml:"type,attr"`
				Index     string `xml:"index,attr"`
				PCIHole64 *struct {
					Size string `xml:"size,attr"`
				} `xml:"pcihole64"`
			} `xml:"controller"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingControllerPCIHole
	for _, controller := range domain.Devices.Controllers {
		if strings.ToLower(strings.TrimSpace(controller.Type)) != "pci" || controller.PCIHole64 == nil {
			continue
		}
		value, err := strconv.ParseUint(strings.TrimSpace(controller.PCIHole64.Size), 10, 64)
		if err == nil && value > 0 {
			continue
		}
		out = append(out, missingControllerPCIHole{
			Type:  strings.TrimSpace(controller.Type),
			Index: strings.TrimSpace(controller.Index),
		})
	}
	return out
}
