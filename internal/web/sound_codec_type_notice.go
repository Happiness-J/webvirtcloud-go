package web

import (
	"encoding/xml"
	"strings"
)

// soundsWithoutCodecType reports that a readable definition has at least one
// sound device with a codec element whose type is blank or not duplex, micro,
// or output. The card then has no usable codec type. A sound device without a
// codec element is not marked; that is the separate missing-codec notice. The
// sound model is not consulted here. A guest with no sound device is not
// marked. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as an unknown codec type. The result never changes
// the sound device.
func soundsWithoutCodecType(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Sounds []struct {
				Codecs []struct {
					Type *string `xml:"type,attr"`
				} `xml:"codec"`
			} `xml:"sound"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{"duplex": true, "micro": true, "output": true}
	for _, sound := range parsed.Devices.Sounds {
		for _, codec := range sound.Codecs {
			if codec.Type == nil || !known[strings.ToLower(strings.TrimSpace(*codec.Type))] {
				return true
			}
		}
	}
	return false
}
