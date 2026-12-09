package web

import (
	"encoding/xml"
	"strings"
)

// graphicsWithoutCompression reports that a readable definition has at least
// one graphics console whose compression attribute is present but blank or
// not one of the known modes. The console then has no usable compression.
// Omitting compression is not marked. The graphics type is not consulted
// here. A guest with no graphics console is not marked. A definition that
// cannot be parsed is not marked, so a lookup failure is not shown as an
// invalid compression mode. The result never changes the console.
func graphicsWithoutCompression(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				Compression *string `xml:"compression,attr"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{"auto": true, "never": true, "always": true, "off": true}
	for _, graphics := range parsed.Devices.Graphics {
		if graphics.Compression != nil && !known[strings.ToLower(strings.TrimSpace(*graphics.Compression))] {
			return true
		}
	}
	return false
}
