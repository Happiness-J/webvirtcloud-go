package web

import (
	"encoding/xml"
	"strings"
)

// emulatedSound is a sound device that is not virtio. The notice only
// compares the configured model and never changes it. A missing sound
// device is not listed.
type emulatedSound struct {
	Model string
}

// emulatedSoundModel lists sound devices whose model is not virtio. An empty
// model is not treated as virtio. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as an emulated card. The result
// never changes the sound device.
func emulatedSoundModel(xmlText string) []emulatedSound {
	if strings.TrimSpace(xmlText) == "" {
		return nil
	}
	var parsed struct {
		Devices struct {
			Sounds []struct {
				Model string `xml:"model,attr"`
			} `xml:"sound"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return nil
	}
	var out []emulatedSound
	for _, item := range parsed.Devices.Sounds {
		model := strings.ToLower(strings.TrimSpace(item.Model))
		if model == "" || model == "virtio" {
			continue
		}
		out = append(out, emulatedSound{Model: model})
	}
	return out
}
