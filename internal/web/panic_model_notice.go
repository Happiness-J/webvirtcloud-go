package web

import (
	"encoding/xml"
	"strings"
)

// panicsWithoutModel reports that a readable definition has at least one
// panic device whose model is not one of the known models. Crash notice
// then uses the default model. Whether crash information is enabled is a
// separate notice and is not consulted here. A guest with no panic device
// is not marked. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as a missing model. The result never changes
// the device.
func panicsWithoutModel(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Panics []struct {
				Model string `xml:"model,attr"`
			} `xml:"panic"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Panics) == 0 {
		return false
	}
	known := map[string]bool{
		"isa":     true,
		"pseries": true,
		"hyperv":  true,
		"s390":    true,
		"pvpanic": true,
	}
	for _, panicDev := range parsed.Devices.Panics {
		if !known[strings.ToLower(strings.TrimSpace(panicDev.Model))] {
			return true
		}
	}
	return false
}
