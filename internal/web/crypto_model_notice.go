package web

import (
	"encoding/xml"
	"strings"
)

// cryptosWithoutModel reports that a readable definition has at least one
// crypto device whose model is not the known virtio model. The device then
// uses the default model. The RNG model is a separate notice and is not
// consulted here. A guest with no crypto device is not marked. A definition
// that cannot be parsed is not marked, so a lookup failure is not shown as
// a missing model. The result never changes the device.
func cryptosWithoutModel(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Cryptos []struct {
				Model string `xml:"model,attr"`
			} `xml:"crypto"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Cryptos) == 0 {
		return false
	}
	for _, device := range parsed.Devices.Cryptos {
		if strings.ToLower(strings.TrimSpace(device.Model)) != "virtio" {
			return true
		}
	}
	return false
}
