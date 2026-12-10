package web

import (
	"encoding/xml"
	"strings"
)

// graphicsWithoutWait reports that a readable definition has at least one
// graphics console whose wait attribute is present but blank or not yes or
// no. The console then has no usable connection-wait switch. A graphics
// console without a wait attribute is not marked. The separate graphics
// multi-user notice is not consulted here. A guest with no graphics console
// is not marked. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an invalid connection-wait switch. The
// result never changes the console.
func graphicsWithoutWait(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				Wait *string `xml:"wait,attr"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, graphics := range parsed.Devices.Graphics {
		if graphics.Wait == nil {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(*graphics.Wait)) {
		case "yes", "no":
		default:
			return true
		}
	}
	return false
}
