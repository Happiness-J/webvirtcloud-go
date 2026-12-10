package web

import (
	"encoding/xml"
	"path"
	"strings"
)

// graphicsWithoutSocket reports that a readable definition has at least one
// graphics console whose socket attribute is present but blank or not an
// absolute path. The console then has no usable socket path. A graphics
// console without a socket attribute is not marked. The separate graphics
// websocket notice is not consulted here. A guest with no graphics console
// is not marked. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an invalid socket path. The result never
// changes the console.
func graphicsWithoutSocket(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				Socket *string `xml:"socket,attr"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, graphics := range parsed.Devices.Graphics {
		if graphics.Socket == nil {
			continue
		}
		value := strings.TrimSpace(*graphics.Socket)
		if !path.IsAbs(value) || strings.ContainsAny(value, "\r\n") {
			return true
		}
	}
	return false
}
