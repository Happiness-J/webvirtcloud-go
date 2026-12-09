package web

import (
	"encoding/xml"
	"strings"
)

// graphicsWithoutPowerControl reports that a readable definition has at
// least one graphics console whose powerControl attribute is present but
// blank or not yes or no. The console then has no usable power-control
// switch. Omitting powerControl is not marked. Graphics compression is not
// consulted here. A guest with no graphics console is not marked. A
// definition that cannot be parsed is not marked, so a lookup failure is
// not shown as an invalid switch. The result never changes the console.
func graphicsWithoutPowerControl(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				PowerControl *string `xml:"powerControl,attr"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, graphics := range parsed.Devices.Graphics {
		if graphics.PowerControl == nil {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(*graphics.PowerControl)) {
		case "yes", "no":
		default:
			return true
		}
	}
	return false
}
