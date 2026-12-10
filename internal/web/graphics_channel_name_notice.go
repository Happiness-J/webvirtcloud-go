package web

import (
	"encoding/xml"
	"strings"
)

// graphicsWithoutChannelName reports that a readable definition has at least
// one graphics console with a channel element whose name is blank or not
// main, display, inputs, cursor, playback, record, smartcard, or usbredir.
// The console then has no usable channel name. A graphics console without a
// channel element is not marked. The graphics defaultMode notice is not
// consulted here. A guest with no graphics console is not marked. A
// definition that cannot be parsed is not marked, so a lookup failure is not
// shown as an invalid channel name. The result never changes the console.
func graphicsWithoutChannelName(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				Channels []struct {
					Name *string `xml:"name,attr"`
				} `xml:"channel"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{
		"main":      true,
		"display":   true,
		"inputs":    true,
		"cursor":    true,
		"playback":  true,
		"record":    true,
		"smartcard": true,
		"usbredir":  true,
	}
	for _, graphics := range parsed.Devices.Graphics {
		for _, channel := range graphics.Channels {
			value := ""
			if channel.Name != nil {
				value = *channel.Name
			}
			if !known[strings.ToLower(strings.TrimSpace(value))] {
				return true
			}
		}
	}
	return false
}
