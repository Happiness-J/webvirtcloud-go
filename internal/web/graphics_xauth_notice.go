package web

import (
	"encoding/xml"
	"path"
	"strings"
)

// graphicsWithoutXAuth reports that a readable definition has at least one
// graphics console whose xauth attribute is present but blank or not an
// absolute path. The console then has no usable authentication file. A
// graphics console without an xauth attribute is not marked. The separate
// graphics display notice is not consulted here. A guest with no graphics
// console is not marked. A definition that cannot be parsed is not marked,
// so a lookup failure is not shown as an invalid authentication file. The
// result never changes the console.
func graphicsWithoutXAuth(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				XAuth *string `xml:"xauth,attr"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, graphics := range parsed.Devices.Graphics {
		if graphics.XAuth == nil {
			continue
		}
		value := strings.TrimSpace(*graphics.XAuth)
		if !path.IsAbs(value) || strings.ContainsAny(value, "\r\n") {
			return true
		}
	}
	return false
}
