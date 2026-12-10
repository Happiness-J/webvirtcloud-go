package web

import (
	"encoding/xml"
	"strings"
)

// graphicsWithoutPlaybackCompression reports that a readable definition has
// at least one graphics console whose playback element is present and whose
// compression attribute is blank or not on or off. The console then has no
// usable audio stream compression. A graphics console without a playback
// element is not marked. Graphics lossless compression is not consulted
// here. A guest with no graphics console is not marked. A definition that
// cannot be parsed is not marked, so a lookup failure is not shown as an
// invalid playback compression. The result never changes the console.
func graphicsWithoutPlaybackCompression(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				Playback *struct {
					Compression *string `xml:"compression,attr"`
				} `xml:"playback"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{
		"on":  true,
		"off": true,
	}
	for _, graphics := range parsed.Devices.Graphics {
		if graphics.Playback == nil {
			continue
		}
		value := ""
		if graphics.Playback.Compression != nil {
			value = *graphics.Playback.Compression
		}
		if !known[strings.ToLower(strings.TrimSpace(value))] {
			return true
		}
	}
	return false
}
