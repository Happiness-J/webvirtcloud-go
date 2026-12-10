package web

import (
	"encoding/xml"
	"strings"
)

// graphicsWithoutMultiUser reports that a readable definition has at least
// one graphics console whose multiUser attribute is present but blank or not
// yes or no. The console then has no usable multi-user switch. A graphics
// console without a multiUser attribute is not marked. The separate graphics
// peer-to-peer notice is not consulted here. A guest with no graphics console
// is not marked. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an invalid multi-user switch. The result
// never changes the console.
func graphicsWithoutMultiUser(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				MultiUser *string `xml:"multiUser,attr"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, graphics := range parsed.Devices.Graphics {
		if graphics.MultiUser == nil {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(*graphics.MultiUser)) {
		case "yes", "no":
		default:
			return true
		}
	}
	return false
}
