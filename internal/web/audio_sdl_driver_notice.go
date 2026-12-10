package web

import (
	"encoding/xml"
	"strings"
)

// missingAudioSDLDriver is one SDL audio device whose driver attribute is
// present but empty or not esd, alsa, arts, or pulseaudio. The device then
// has no usable SDL driver. A device that omits driver is not marked. A
// filled audio type does not count as an SDL driver. The audio type notice
// is separate and is not consulted here. The notice only names the device
// and never changes it.
type missingAudioSDLDriver struct {
	ID string
}

// audiosWithoutSDLDriver lists SDL audio devices that fill driver with a
// blank value or a value other than esd, alsa, arts, or pulseaudio. A guest
// with no audio device, and a device that omits driver, are not marked.
// driver on another backend, or on an input or output element, is not this
// driver. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as an invalid SDL driver. The result never changes a
// device.
func audiosWithoutSDLDriver(domainXML string) []missingAudioSDLDriver {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Audios []struct {
				ID     string  `xml:"id,attr"`
				Type   string  `xml:"type,attr"`
				Driver *string `xml:"driver,attr"`
			} `xml:"audio"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingAudioSDLDriver
	for _, audio := range domain.Devices.Audios {
		if !strings.EqualFold(strings.TrimSpace(audio.Type), "sdl") || audio.Driver == nil || sdlDriverAttribute(audio.Driver) {
			continue
		}
		out = append(out, missingAudioSDLDriver{ID: strings.TrimSpace(audio.ID)})
	}
	return out
}

func sdlDriverAttribute(value *string) bool {
	if value == nil {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(*value)) {
	case "esd", "alsa", "arts", "pulseaudio":
		return *value == strings.TrimSpace(*value)
	default:
		return false
	}
}
