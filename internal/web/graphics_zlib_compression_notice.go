package web

import (
	"encoding/xml"
	"strings"
)

// graphicsWithoutZlibCompression reports that a readable definition has at
// least one graphics console whose zlib element is present and whose
// compression attribute is blank or not auto, never, or always. The console
// then has no usable WAN lossless compression. A graphics console without a
// zlib element is not marked. Graphics JPEG compression is not consulted
// here. A guest with no graphics console is not marked. A definition that
// cannot be parsed is not marked, so a lookup failure is not shown as an
// invalid zlib compression. The result never changes the console.
func graphicsWithoutZlibCompression(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				Zlib *struct {
					Compression *string `xml:"compression,attr"`
				} `xml:"zlib"`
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
		if graphics.Zlib == nil {
			continue
		}
		value := ""
		if graphics.Zlib.Compression != nil {
			value = *graphics.Zlib.Compression
		}
		if !known[strings.ToLower(strings.TrimSpace(value))] {
			return true
		}
	}
	return false
}
