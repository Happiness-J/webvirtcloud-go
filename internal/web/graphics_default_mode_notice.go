package web

import (
	"encoding/xml"
	"strings"
)

// graphicsWithoutDefaultMode reports that a readable definition has at
// least one graphics console whose defaultMode attribute is present but
// blank or not any, secure, or insecure. The console then has no usable
// default channel security policy. Omitting defaultMode is not marked.
// Graphics power control is not consulted here. A guest with no graphics
// console is not marked. A definition that cannot be parsed is not marked,
// so a lookup failure is not shown as an invalid policy. The result never
// changes the console.
func graphicsWithoutDefaultMode(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				DefaultMode *string `xml:"defaultMode,attr"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, graphics := range parsed.Devices.Graphics {
		if graphics.DefaultMode == nil {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(*graphics.DefaultMode)) {
		case "any", "secure", "insecure":
		default:
			return true
		}
	}
	return false
}
