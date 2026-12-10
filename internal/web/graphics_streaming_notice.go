package web

import (
	"encoding/xml"
	"strings"
)

// graphicsWithoutStreamingMode reports that a readable definition has at
// least one graphics console whose streaming element is present and whose
// mode attribute is blank or not filter, all, or off. The console then has
// no usable video streaming mode. A graphics console without a streaming
// element is not marked. Graphics image compression is not consulted here.
// A guest with no graphics console is not marked. A definition that cannot
// be parsed is not marked, so a lookup failure is not shown as an invalid
// streaming mode. The result never changes the console.
func graphicsWithoutStreamingMode(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				Streaming *struct {
					Mode *string `xml:"mode,attr"`
				} `xml:"streaming"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{
		"filter": true,
		"all":    true,
		"off":    true,
	}
	for _, graphics := range parsed.Devices.Graphics {
		if graphics.Streaming == nil {
			continue
		}
		value := ""
		if graphics.Streaming.Mode != nil {
			value = *graphics.Streaming.Mode
		}
		if !known[strings.ToLower(strings.TrimSpace(value))] {
			return true
		}
	}
	return false
}
