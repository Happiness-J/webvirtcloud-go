package web

import (
	"encoding/xml"
	"strings"
)

// audiosWithoutType reports that a readable definition has at least one
// audio device whose type is not one of the known backends. Playback then
// uses the default type. The sound-card audio id is a separate notice and
// is not consulted here. A guest with no audio device is not marked. A
// definition that cannot be parsed is not marked, so a lookup failure is
// not shown as a missing type. The result never changes the device.
func audiosWithoutType(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Audios []struct {
				Type string `xml:"type,attr"`
			} `xml:"audio"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Audios) == 0 {
		return false
	}
	known := map[string]bool{
		"none": true, "dbus": true, "alsa": true, "coreaudio": true,
		"jack": true, "oss": true, "pipewire": true, "pulseaudio": true,
		"sdl": true, "spice": true, "file": true,
	}
	for _, audio := range parsed.Devices.Audios {
		if !known[strings.ToLower(strings.TrimSpace(audio.Type))] {
			return true
		}
	}
	return false
}
