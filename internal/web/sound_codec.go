package web

import (
	"encoding/xml"
	"strings"
)

// soundWithoutCodec reports that a readable definition already has a sound
// device but does not fill in a codec type. A missing codec element, or a
// type that is blank, leaves the guest on the default audio codec. A guest
// with no sound device and a definition that cannot be parsed are not marked,
// so this stays distinct from whether the card is an emulated model and from
// whether multichannel is on. The result never changes the sound device.
func soundWithoutCodec(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Sounds []struct {
				Codec struct {
					Type string `xml:"type,attr"`
				} `xml:"codec"`
			} `xml:"sound"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, item := range parsed.Devices.Sounds {
		if strings.TrimSpace(item.Codec.Type) == "" {
			return true
		}
	}
	return false
}
