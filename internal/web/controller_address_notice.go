package web

import (
	"encoding/xml"
	"strings"
)

// missingControllerAddress is a controller whose address does not name a
// bus slot. The controller then has no recognizable address. The type and
// index notices are separate and do not fill this one. The notice only names
// the controller and never changes it.
type missingControllerAddress struct {
	Type  string
	Index string
}

// controllersWithoutAddress lists controllers that do not fill address type.
// A known controller type or index does not count as an address. A definition
// that cannot be parsed, and a guest with no controller, are not marked. The
// result never changes the controller.
func controllersWithoutAddress(domainXML string) []missingControllerAddress {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Controllers []struct {
				Type    string `xml:"type,attr"`
				Index   string `xml:"index,attr"`
				Address struct {
					Type string `xml:"type,attr"`
				} `xml:"address"`
			} `xml:"controller"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingControllerAddress
	for _, controller := range domain.Devices.Controllers {
		if strings.TrimSpace(controller.Address.Type) != "" {
			continue
		}
		out = append(out, missingControllerAddress{
			Type:  strings.TrimSpace(controller.Type),
			Index: strings.TrimSpace(controller.Index),
		})
	}
	return out
}
