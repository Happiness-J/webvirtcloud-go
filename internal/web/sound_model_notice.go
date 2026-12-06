package web

import (
	"encoding/xml"
	"strings"
)

// soundsWithoutModel reports that a readable definition has at least one
// sound device whose model is not one of the known models. The device then
// uses the default model. Multichannel and codec notices are separate and
// are not consulted here. A guest with no sound device is not marked. A
// definition that cannot be parsed is not marked, so a lookup failure is
// not shown as a missing model. The result never changes the sound device.
func soundsWithoutModel(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Sounds []struct {
				Model string `xml:"model,attr"`
			} `xml:"sound"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Sounds) == 0 {
		return false
	}
	known := map[string]bool{
		"sb16": true, "es1370": true, "pcspk": true, "ac97": true,
		"ich6": true, "ich7": true, "ich9": true, "usb": true, "virtio": true,
	}
	for _, sound := range parsed.Devices.Sounds {
		if !known[strings.ToLower(strings.TrimSpace(sound.Model))] {
			return true
		}
	}
	return false
}
