package web

import (
	"encoding/xml"
	"strings"
)

// graphicsWithoutJPEGCompression reports that a readable definition has at
// least one graphics console whose jpeg element is present and whose
// compression attribute is blank or not auto, never, or always. The console
// then has no usable WAN image compression. A graphics console without a jpeg
// element is not marked. Graphics image compression is not consulted here. A
// guest with no graphics console is not marked. A definition that cannot be
// parsed is not marked, so a lookup failure is not shown as an invalid JPEG
// compression. The result never changes the console.
func graphicsWithoutJPEGCompression(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				JPEG *struct {
					Compression *string `xml:"compression,attr"`
				} `xml:"jpeg"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{
		"auto":   true,
		"never":  true,
		"always": true,
	}
	for _, graphics := range parsed.Devices.Graphics {
		if graphics.JPEG == nil {
			continue
		}
		value := ""
		if graphics.JPEG.Compression != nil {
			value = *graphics.JPEG.Compression
		}
		if !known[strings.ToLower(strings.TrimSpace(value))] {
			return true
		}
	}
	return false
}
