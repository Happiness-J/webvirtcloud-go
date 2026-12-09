package web

import (
	"encoding/xml"
	"strings"
)

// soundsWithoutAudioID reports that a readable definition has at least one
// sound device with an audio element whose id is blank. The card then has
// no usable audio backend. A sound device without an audio element is not
// marked; that is the separate blank-audio notice. The sound model is not
// consulted here. A guest with no sound device is not marked. A definition
// that cannot be parsed is not marked, so a lookup failure is not shown as
// a missing backend. The result never changes the sound device.
func soundsWithoutAudioID(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Sounds []struct {
				Audio *struct {
					ID string `xml:"id,attr"`
				} `xml:"audio"`
			} `xml:"sound"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, sound := range parsed.Devices.Sounds {
		if sound.Audio != nil && strings.TrimSpace(sound.Audio.ID) == "" {
			return true
		}
	}
	return false
}
