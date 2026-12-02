package web

import (
	"encoding/xml"
	"strings"
)

// soundWithoutStreams reports that a readable definition already has a sound
// device but does not fill in streams. A missing attribute, or a value that
// is blank, leaves multi-path audio on the default stream count. A guest
// with no sound device and a definition that cannot be parsed are not marked,
// so this stays distinct from whether the card is an emulated model, whether
// multichannel is on, and whether a codec type is filled in. The result never
// changes the sound device.
func soundWithoutStreams(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Sounds []struct {
				Streams string `xml:"streams,attr"`
			} `xml:"sound"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, item := range parsed.Devices.Sounds {
		if strings.TrimSpace(item.Streams) == "" {
			return true
		}
	}
	return false
}
