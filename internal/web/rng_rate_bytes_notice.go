package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// rngsWithoutRateBytes reports that a readable definition has at least one
// RNG device with a rate element whose bytes value is blank or not a
// positive integer. The device then has no usable rate in bytes. A device
// without a rate element is not marked; that is the separate missing-rate
// notice. The period is not consulted here. A guest with no RNG device is
// not marked. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as an invalid byte count. The result never changes
// the device.
func rngsWithoutRateBytes(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			RNGs []struct {
				Rate *struct {
					Bytes string `xml:"bytes,attr"`
				} `xml:"rate"`
			} `xml:"rng"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, rng := range parsed.Devices.RNGs {
		if rng.Rate == nil {
			continue
		}
		value, err := strconv.ParseUint(strings.TrimSpace(rng.Rate.Bytes), 10, 64)
		if err != nil || value == 0 {
			return true
		}
	}
	return false
}
