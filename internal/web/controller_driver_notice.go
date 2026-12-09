package web

import (
	"encoding/xml"
	"strings"
)

// missingControllerDriver is a controller that does not name a driver. The
// controller then has no driver name. The controller model notice is
// separate and does not fill this one. The notice only names the controller
// and never changes it.
type missingControllerDriver struct {
	Type  string
	Index string
}

// controllersWithoutDriver lists controllers that already exist but do not
// fill driver name. A known type, index, model, or address does not count as
// the driver. A definition that cannot be parsed, and a guest with no
// controller, are not marked. The result never changes the controller.
func controllersWithoutDriver(domainXML string) []missingControllerDriver {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Controllers []struct {
				Type   string `xml:"type,attr"`
				Index  string `xml:"index,attr"`
				Driver struct {
					Name string `xml:"name,attr"`
				} `xml:"driver"`
			} `xml:"controller"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingControllerDriver
	for _, controller := range domain.Devices.Controllers {
		if strings.TrimSpace(controller.Driver.Name) != "" {
			continue
		}
		out = append(out, missingControllerDriver{
			Type:  strings.TrimSpace(controller.Type),
			Index: strings.TrimSpace(controller.Index),
		})
	}
	return out
}
