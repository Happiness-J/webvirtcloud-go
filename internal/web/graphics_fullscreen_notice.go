package web

import (
	"encoding/xml"
	"strings"
)

// graphicsWithoutFullscreen reports that a readable definition has at least
// one graphics console whose fullscreen attribute is present but blank or not
// yes or no. The console then has no usable fullscreen switch. A graphics
// console without a fullscreen attribute is not marked. The separate graphics
// display notice is not consulted here. A guest with no graphics console is
// not marked. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as an invalid fullscreen switch. The result never
// changes the console.
func graphicsWithoutFullscreen(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				Fullscreen *string `xml:"fullscreen,attr"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, graphics := range parsed.Devices.Graphics {
		if graphics.Fullscreen == nil {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(*graphics.Fullscreen)) {
		case "yes", "no":
		default:
			return true
		}
	}
	return false
}
