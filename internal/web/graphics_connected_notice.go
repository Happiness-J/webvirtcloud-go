package web

import (
	"encoding/xml"
	"strings"
)

// graphicsWithoutConnected reports that a readable definition has at least
// one graphics console whose connected attribute is present but not connect,
// disconnect, or keep. The console then does not say whether the client
// stays connected. A console without the attribute is not marked. The
// graphics type notice is separate and is not consulted here. A guest with
// no graphics console is not marked. A definition that cannot be parsed is
// not marked, so a lookup failure is not shown as a missing connection
// state. The result never changes the console.
func graphicsWithoutConnected(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				Connected *string `xml:"connected,attr"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{"connect": true, "disconnect": true, "keep": true}
	for _, graphics := range parsed.Devices.Graphics {
		if graphics.Connected == nil {
			continue
		}
		if !known[strings.ToLower(strings.TrimSpace(*graphics.Connected))] {
			return true
		}
	}
	return false
}
