package web

import (
	"encoding/xml"
	"strings"
)

// missingControllerAlias is a controller that does not name an alias. The
// controller then has no stable name. The driver notice is separate and does
// not fill this one. The notice only names the controller and never changes
// it.
type missingControllerAlias struct {
	Type  string
	Index string
}

// controllersWithoutAlias lists controllers that already exist but do not
// fill alias name. A known type, index, model, address, or driver does not
// count as the alias. A definition that cannot be parsed, and a guest with
// no controller, are not marked. The result never changes the controller.
func controllersWithoutAlias(domainXML string) []missingControllerAlias {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Controllers []struct {
				Type  string `xml:"type,attr"`
				Index string `xml:"index,attr"`
				Alias struct {
					Name string `xml:"name,attr"`
				} `xml:"alias"`
			} `xml:"controller"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingControllerAlias
	for _, controller := range domain.Devices.Controllers {
		if strings.TrimSpace(controller.Alias.Name) != "" {
			continue
		}
		out = append(out, missingControllerAlias{
			Type:  strings.TrimSpace(controller.Type),
			Index: strings.TrimSpace(controller.Index),
		})
	}
	return out
}
