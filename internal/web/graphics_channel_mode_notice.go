package web

import (
	"encoding/xml"
	"strings"
)

// graphicsWithoutChannelMode reports that a readable definition has at least
// one graphics console with a channel element whose mode is blank or not
// secure or insecure. The console then has no usable channel security mode.
// A graphics console without a channel element is not marked. The graphics
// defaultMode notice is not consulted here. A guest with no graphics console
// is not marked. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an invalid channel mode. The result never
// changes the console.
func graphicsWithoutChannelMode(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				Channels []struct {
					Mode *string `xml:"mode,attr"`
				} `xml:"channel"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, graphics := range parsed.Devices.Graphics {
		for _, channel := range graphics.Channels {
			value := ""
			if channel.Mode != nil {
				value = *channel.Mode
			}
			switch strings.ToLower(strings.TrimSpace(value)) {
			case "secure", "insecure":
			default:
				return true
			}
		}
	}
	return false
}
