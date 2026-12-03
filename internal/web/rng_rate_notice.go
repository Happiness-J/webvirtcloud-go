package web

import (
	"encoding/xml"
	"strings"
)

// rngsWithoutRate reports that a readable definition has at least one RNG
// device that does not set both rate period and bytes. Entropy then uses
// the default rate. The RNG backend is a separate notice and is not
// consulted here. A guest with no RNG device is not marked. A definition
// that cannot be parsed is not marked, so a lookup failure is not shown as
// a missing rate. The result never changes the device.
func rngsWithoutRate(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			RNGs []struct {
				Rate struct {
					Bytes  string `xml:"bytes,attr"`
					Period string `xml:"period,attr"`
				} `xml:"rate"`
			} `xml:"rng"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.RNGs) == 0 {
		return false
	}
	for _, rng := range parsed.Devices.RNGs {
		if strings.TrimSpace(rng.Rate.Bytes) == "" || strings.TrimSpace(rng.Rate.Period) == "" {
			return true
		}
	}
	return false
}
