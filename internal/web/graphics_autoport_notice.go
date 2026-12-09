package web

import (
	"encoding/xml"
	"strings"
)

// graphicsWithoutAutoport reports that a readable definition has at least one
// graphics console whose autoport attribute is present but not yes or no.
// The console then does not say whether its port is assigned automatically.
// A console without the attribute is not marked. The port notice is separate
// and is not consulted here. A guest with no graphics console is not marked.
// A definition that cannot be parsed is not marked, so a lookup failure is
// not shown as a missing autoport. The result never changes the console.
func graphicsWithoutAutoport(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				Autoport *string `xml:"autoport,attr"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{"yes": true, "no": true}
	for _, graphics := range parsed.Devices.Graphics {
		if graphics.Autoport == nil {
			continue
		}
		if !known[strings.ToLower(strings.TrimSpace(*graphics.Autoport))] {
			return true
		}
	}
	return false
}
