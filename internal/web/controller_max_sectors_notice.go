package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// missingControllerMaxSectors is a controller that names driver max_sectors
// but does not give it a non-negative whole number. A controller without a
// driver element, or a driver that omits max_sectors, is not marked. The
// command-count notice is separate and does not fill this one. The notice
// only names the controller and never shows or changes the sector cap.
type missingControllerMaxSectors struct {
	Type  string
	Index string
}

// controllersWithoutMaxSectors lists controllers whose driver element has a
// max_sectors attribute that is empty or not a non-negative whole number.
// Omitting the attribute, omitting the driver, or writing zero or another
// non-negative integer is not marked. A command count does not count as the
// sector cap. A definition that cannot be parsed, and a guest with no such
// controller, are not marked. The result never changes the controller.
func controllersWithoutMaxSectors(domainXML string) []missingControllerMaxSectors {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Controllers []struct {
				Type   string `xml:"type,attr"`
				Index  string `xml:"index,attr"`
				Driver *struct {
					MaxSectors *string `xml:"max_sectors,attr"`
				} `xml:"driver"`
			} `xml:"controller"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingControllerMaxSectors
	for _, controller := range domain.Devices.Controllers {
		if controller.Driver == nil || controller.Driver.MaxSectors == nil {
			continue
		}
		value := strings.TrimSpace(*controller.Driver.MaxSectors)
		if value != "" {
			if _, err := strconv.ParseUint(value, 10, 32); err == nil {
				continue
			}
		}
		out = append(out, missingControllerMaxSectors{
			Type:  strings.TrimSpace(controller.Type),
			Index: strings.TrimSpace(controller.Index),
		})
	}
	return out
}
