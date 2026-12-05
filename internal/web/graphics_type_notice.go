package web

import (
	"encoding/xml"
	"strings"
)

// graphicsWithoutType reports that a readable definition has at least one
// graphics console whose type is not one of the known protocols. The console
// then has no explicit protocol. Listen address and password checks are
// separate notices and are not consulted here. A guest with no graphics
// console is not marked. A definition that cannot be parsed is not marked,
// so a lookup failure is not shown as a missing type. The result never
// changes the console.
func graphicsWithoutType(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				Type string `xml:"type,attr"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Graphics) == 0 {
		return false
	}
	known := map[string]bool{
		"sdl": true, "vnc": true, "spice": true, "rdp": true,
		"desktop": true, "dbus": true, "egl-headless": true,
	}
	for _, graphics := range parsed.Devices.Graphics {
		if !known[strings.ToLower(strings.TrimSpace(graphics.Type))] {
			return true
		}
	}
	return false
}
