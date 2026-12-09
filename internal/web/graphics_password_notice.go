package web

import (
	"encoding/xml"
	"strings"
)

// graphicsWithoutPassword reports that a readable definition has at least one
// graphics console without a passwd attribute. The console then has no
// access password. The value itself is never returned. The graphics type is
// separate and is not consulted here. A guest with no graphics console is
// not marked. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as a missing password. The result never changes the
// console.
func graphicsWithoutPassword(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				Password *string `xml:"passwd,attr"`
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
		if graphics.Password == nil || strings.TrimSpace(*graphics.Password) == "" {
			return true
		}
	}
	return false
}
