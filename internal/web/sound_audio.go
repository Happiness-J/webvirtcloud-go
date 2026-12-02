package web

import (
	"encoding/xml"
	"strings"
)

// soundWithoutAudio reports that a readable definition already has a sound
// device but does not fill in an audio backend id. A missing audio element,
// or an id that is blank, leaves playback on the default backend. A guest
// with no sound device and a definition that cannot be parsed are not marked,
// so this stays distinct from whether streams is filled in and whether a
// codec type is filled in. The result never changes the sound device.
func soundWithoutAudio(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Sounds []struct {
				Audio struct {
					ID string `xml:"id,attr"`
				} `xml:"audio"`
			} `xml:"sound"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, item := range parsed.Devices.Sounds {
		if strings.TrimSpace(item.Audio.ID) == "" {
			return true
		}
	}
	return false
}
