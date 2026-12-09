package web

import (
	"encoding/xml"
	"strings"
)

// soundsWithoutMultichannel reports that a readable definition has at least
// one sound device whose multichannel attribute is present but not yes or no.
// The card then does not say whether multichannel output is on. Omitting
// multichannel is not marked; that is the separate multichannel-off notice.
// The sound model is not consulted here. A guest with no sound device is not
// marked. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as an invalid multichannel value. The result never
// changes the sound device.
func soundsWithoutMultichannel(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Sounds []struct {
				Multichannel *string `xml:"multichannel,attr"`
			} `xml:"sound"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{"yes": true, "no": true}
	for _, sound := range parsed.Devices.Sounds {
		if sound.Multichannel != nil && !known[strings.ToLower(strings.TrimSpace(*sound.Multichannel))] {
			return true
		}
	}
	return false
}
