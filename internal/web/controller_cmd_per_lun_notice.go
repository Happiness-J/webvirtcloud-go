package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// missingControllerCommandsPerLUN is a controller that names driver
// cmd_per_lun but does not give it a non-negative whole number. A controller
// without a driver element, or a driver that omits cmd_per_lun, is not marked.
// The queue notice is separate and does not fill this one. The notice only
// names the controller and never shows or changes the command count.
type missingControllerCommandsPerLUN struct {
	Type  string
	Index string
}

// controllersWithoutCommandsPerLUN lists controllers whose driver element has
// a cmd_per_lun attribute that is empty or not a non-negative whole number.
// Omitting the attribute, omitting the driver, or writing zero or another
// non-negative integer is not marked. A queue count does not count as the
// command count. A definition that cannot be parsed, and a guest with no such
// controller, are not marked. The result never changes the controller.
func controllersWithoutCommandsPerLUN(domainXML string) []missingControllerCommandsPerLUN {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Controllers []struct {
				Type   string `xml:"type,attr"`
				Index  string `xml:"index,attr"`
				Driver *struct {
					CommandsPerLUN *string `xml:"cmd_per_lun,attr"`
				} `xml:"driver"`
			} `xml:"controller"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingControllerCommandsPerLUN
	for _, controller := range domain.Devices.Controllers {
		if controller.Driver == nil || controller.Driver.CommandsPerLUN == nil {
			continue
		}
		value := strings.TrimSpace(*controller.Driver.CommandsPerLUN)
		if value != "" {
			if _, err := strconv.ParseUint(value, 10, 32); err == nil {
				continue
			}
		}
		out = append(out, missingControllerCommandsPerLUN{
			Type:  strings.TrimSpace(controller.Type),
			Index: strings.TrimSpace(controller.Index),
		})
	}
	return out
}
