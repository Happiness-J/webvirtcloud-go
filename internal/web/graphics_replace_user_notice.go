package web

import (
	"encoding/xml"
	"strings"
)

// graphicsWithoutReplaceUser reports that a readable definition has at least
// one graphics console whose replaceUser attribute is present but blank or
// not yes or no. The console then has no usable replace-user switch. A
// graphics console without a replaceUser attribute is not marked. The
// separate graphics multi-user notice is not consulted here. A guest with no
// graphics console is not marked. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as an invalid replace-user
// switch. The result never changes the console.
func graphicsWithoutReplaceUser(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				ReplaceUser *string `xml:"replaceUser,attr"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, graphics := range parsed.Devices.Graphics {
		if graphics.ReplaceUser == nil {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(*graphics.ReplaceUser)) {
		case "yes", "no":
		default:
			return true
		}
	}
	return false
}
