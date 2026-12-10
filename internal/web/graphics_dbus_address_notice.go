package web

import (
	"encoding/xml"
	"strings"
)

// graphicsWithoutDBusAddress reports that a readable definition has at
// least one graphics console whose address attribute is present but blank.
// The console then has no usable bus address. A graphics console without an
// address attribute is not marked. The separate graphics address type notice
// is not consulted here. A guest with no graphics console is not marked. A
// definition that cannot be parsed is not marked, so a lookup failure is not
// shown as a blank bus address. The result never changes the console.
func graphicsWithoutDBusAddress(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				Address *string `xml:"address,attr"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, graphics := range parsed.Devices.Graphics {
		if graphics.Address == nil {
			continue
		}
		if strings.TrimSpace(*graphics.Address) == "" {
			return true
		}
	}
	return false
}
