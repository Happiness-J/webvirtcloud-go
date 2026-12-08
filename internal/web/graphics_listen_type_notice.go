package web

import (
	"encoding/xml"
	"strings"
)

// graphicsWithoutListenType reports that a readable definition has at least
// one graphics console whose listen type is not one of the known kinds. The
// console then listens in the default way. The graphics protocol type is a
// separate notice and is not consulted here. A guest with no graphics
// console is not marked. A definition that cannot be parsed is not marked,
// so a lookup failure is not shown as a missing listen type. The result
// never changes the console.
func graphicsWithoutListenType(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				Listen    string `xml:"listen,attr"`
				Listeners []struct {
					Type string `xml:"type,attr"`
				} `xml:"listen"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Graphics) == 0 {
		return false
	}
	known := map[string]bool{"address": true, "network": true, "socket": true, "none": true}
	for _, graphics := range parsed.Devices.Graphics {
		if len(graphics.Listeners) == 0 {
			return true
		}
		for _, listener := range graphics.Listeners {
			if !known[strings.ToLower(strings.TrimSpace(listener.Type))] {
				return true
			}
		}
	}
	return false
}
