package web

import (
	"encoding/xml"
	"strings"
)

// consolesWithoutSourceMode reports that a readable definition has at least
// one text console with a source element whose mode is blank or not bind,
// connect, or server. The console then has no usable source mode. A text
// console without a source element is not marked. The console target type
// is not consulted here. A guest with no text console is not marked. A
// definition that cannot be parsed is not marked, so a lookup failure is
// not shown as an invalid mode. The result never changes the console.
func consolesWithoutSourceMode(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Consoles []struct {
				Source *struct {
					Mode string `xml:"mode,attr"`
				} `xml:"source"`
			} `xml:"console"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{"bind": true, "connect": true, "server": true}
	for _, console := range parsed.Devices.Consoles {
		if console.Source != nil && !known[strings.ToLower(strings.TrimSpace(console.Source.Mode))] {
			return true
		}
	}
	return false
}
