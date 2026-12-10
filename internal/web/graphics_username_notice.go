package web

import (
	"encoding/xml"
	"strings"
)

// graphicsWithoutUsername reports that a readable definition has at least one
// graphics console whose username attribute is present but blank. The console
// then has no usable username. The username value itself is never returned. A
// graphics console without a username attribute is not marked. The separate
// graphics password notice is not consulted here. A guest with no graphics
// console is not marked. A definition that cannot be parsed is not marked, so
// a lookup failure is not shown as a blank username. The result never changes
// the console.
func graphicsWithoutUsername(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				Username *string `xml:"username,attr"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, graphics := range parsed.Devices.Graphics {
		if graphics.Username == nil {
			continue
		}
		if strings.TrimSpace(*graphics.Username) == "" {
			return true
		}
	}
	return false
}
