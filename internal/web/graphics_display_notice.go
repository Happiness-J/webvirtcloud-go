package web

import (
	"encoding/xml"
	"strings"
)

// graphicsWithoutDisplay reports that a readable definition has at least one
// graphics console whose display attribute is present but blank. The console
// then has no usable display. A graphics console without a display attribute
// is not marked. The separate graphics peer-to-peer notice is not consulted
// here. A guest with no graphics console is not marked. A definition that
// cannot be parsed is not marked, so a lookup failure is not shown as a blank
// display. The result never changes the console.
func graphicsWithoutDisplay(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				Display *string `xml:"display,attr"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, graphics := range parsed.Devices.Graphics {
		if graphics.Display == nil {
			continue
		}
		if strings.TrimSpace(*graphics.Display) == "" {
			return true
		}
	}
	return false
}
