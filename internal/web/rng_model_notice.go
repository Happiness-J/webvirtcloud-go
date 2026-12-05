package web

import (
	"encoding/xml"
	"strings"
)

// rngsWithoutModel reports that a readable definition has at least one RNG
// device whose model is not one of the known virtio models. The device then
// uses the default model. The backend and rate are separate notices and are
// not consulted here. A guest with no RNG device is not marked. A definition
// that cannot be parsed is not marked, so a lookup failure is not shown as
// a missing model. The result never changes the device.
func rngsWithoutModel(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			RNGs []struct {
				Model string `xml:"model,attr"`
			} `xml:"rng"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.RNGs) == 0 {
		return false
	}
	known := map[string]bool{
		"virtio": true, "virtio-transitional": true, "virtio-non-transitional": true,
	}
	for _, rng := range parsed.Devices.RNGs {
		if !known[strings.ToLower(strings.TrimSpace(rng.Model))] {
			return true
		}
	}
	return false
}
