package web

import (
	"encoding/xml"
	"strings"
)

// graphicsWithoutMouseMode reports that a readable definition has at least
// one graphics console whose mouse element is present and whose mode
// attribute is blank or not server or client. The console then has no usable
// mouse mode. A graphics console without a mouse element is not marked.
// Graphics clipboard is not consulted here. A guest with no graphics console
// is not marked. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an invalid mouse mode. The result never
// changes the console.
func graphicsWithoutMouseMode(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				Mouse *struct {
					Mode *string `xml:"mode,attr"`
				} `xml:"mouse"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{
		"server": true,
		"client": true,
	}
	for _, graphics := range parsed.Devices.Graphics {
		if graphics.Mouse == nil {
			continue
		}
		value := ""
		if graphics.Mouse.Mode != nil {
			value = *graphics.Mouse.Mode
		}
		if !known[strings.ToLower(strings.TrimSpace(value))] {
			return true
		}
	}
	return false
}
