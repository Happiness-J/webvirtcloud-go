package web

import (
	"encoding/xml"
	"strings"
)

// graphicsWithoutKeymap reports that a readable definition has at least one
// graphics console without a keymap. The console then has no keyboard
// mapping. The graphics type is separate and is not consulted here. A guest
// with no graphics console is not marked. A definition that cannot be parsed
// is not marked, so a lookup failure is not shown as a missing keymap. The
// result never changes the console.
func graphicsWithoutKeymap(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				Keymap *string `xml:"keymap,attr"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Graphics) == 0 {
		return false
	}
	for _, graphics := range parsed.Devices.Graphics {
		if graphics.Keymap == nil || strings.TrimSpace(*graphics.Keymap) == "" {
			return true
		}
	}
	return false
}
