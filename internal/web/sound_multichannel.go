package web

import (
	"encoding/xml"
	"strings"
)

// soundWithoutMultichannel reports that a readable definition already has a
// sound device but does not write multichannel as yes. Left unset, no, or any
// other value, the card can still stay mono. A guest with no sound device and
// a definition that cannot be parsed are not marked, so this stays distinct
// from whether the card is an emulated model. The result never changes the
// sound device.
func soundWithoutMultichannel(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Sounds []struct {
				Multichannel string `xml:"multichannel,attr"`
			} `xml:"sound"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, item := range parsed.Devices.Sounds {
		if strings.ToLower(strings.TrimSpace(item.Multichannel)) != "yes" {
			return true
		}
	}
	return false
}
