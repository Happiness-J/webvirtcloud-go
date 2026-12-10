package web

import (
	"encoding/xml"
	"strings"
)

// graphicsWithoutGLEnable reports that a readable definition has at least
// one graphics console whose gl element is present and whose enable
// attribute is blank or not yes or no. The console then has no usable
// three-dimensional acceleration switch. A graphics console without a gl
// element is not marked. Graphics playback compression is not consulted
// here. A guest with no graphics console is not marked. A definition that
// cannot be parsed is not marked, so a lookup failure is not shown as an
// invalid acceleration switch. The result never changes the console.
func graphicsWithoutGLEnable(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				GL *struct {
					Enable *string `xml:"enable,attr"`
				} `xml:"gl"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{
		"yes": true,
		"no":  true,
	}
	for _, graphics := range parsed.Devices.Graphics {
		if graphics.GL == nil {
			continue
		}
		value := ""
		if graphics.GL.Enable != nil {
			value = *graphics.GL.Enable
		}
		if !known[strings.ToLower(strings.TrimSpace(value))] {
			return true
		}
	}
	return false
}
