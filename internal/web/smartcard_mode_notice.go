package web

import (
	"encoding/xml"
	"strings"
)

// smartcardsWithoutMode reports that a readable definition has at least one
// smartcard whose mode is not one of the known modes. The card then uses the
// default mode. The RNG model is a separate notice and is not consulted
// here. A guest with no smartcard is not marked. A definition that cannot
// be parsed is not marked, so a lookup failure is not shown as a missing
// mode. The result never changes the device.
func smartcardsWithoutMode(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Smartcards []struct {
				Mode string `xml:"mode,attr"`
			} `xml:"smartcard"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Smartcards) == 0 {
		return false
	}
	known := map[string]bool{
		"host": true, "host-certificates": true, "passthrough": true,
	}
	for _, card := range parsed.Devices.Smartcards {
		if !known[strings.ToLower(strings.TrimSpace(card.Mode))] {
			return true
		}
	}
	return false
}
