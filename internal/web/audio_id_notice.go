package web

import (
	"encoding/xml"
	"strings"
)

// audiosWithoutID reports that a readable definition has at least one audio
// device without an id. The device then has no identifier another device can
// reference. The audio type notice is separate and is not consulted here. A
// guest with no audio device is not marked. A definition that cannot be
// parsed is not marked, so a lookup failure is not shown as a missing id.
// The result never changes the device.
func audiosWithoutID(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Audios []struct {
				ID *string `xml:"id,attr"`
			} `xml:"audio"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Audios) == 0 {
		return false
	}
	for _, audio := range parsed.Devices.Audios {
		if audio.ID == nil || strings.TrimSpace(*audio.ID) == "" {
			return true
		}
	}
	return false
}
