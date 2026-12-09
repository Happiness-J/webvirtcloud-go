package web

import (
	"encoding/xml"
	"strings"
)

// graphicsWithoutImageCompression reports that a readable definition has at
// least one graphics console whose image element is present and whose
// compression attribute is blank or not auto_glz, auto_lz, quic, glz, lz, or
// off. The console then has no usable image compression. A graphics console
// without an image element is not marked. Graphics compression is not
// consulted here. A guest with no graphics console is not marked. A
// definition that cannot be parsed is not marked, so a lookup failure is not
// shown as an invalid image compression. The result never changes the
// console.
func graphicsWithoutImageCompression(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				Image *struct {
					Compression *string `xml:"compression,attr"`
				} `xml:"image"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{
		"auto_glz": true,
		"auto_lz":  true,
		"quic":     true,
		"glz":      true,
		"lz":       true,
		"off":      true,
	}
	for _, graphics := range parsed.Devices.Graphics {
		if graphics.Image == nil {
			continue
		}
		value := ""
		if graphics.Image.Compression != nil {
			value = *graphics.Image.Compression
		}
		if !known[strings.ToLower(strings.TrimSpace(value))] {
			return true
		}
	}
	return false
}
