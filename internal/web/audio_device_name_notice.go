package web

import (
	"encoding/xml"
	"strings"
)

// missingAudioDeviceName is one PipeWire or PulseAudio input or output whose
// name attribute is present but empty. That side then has no usable device
// name. A side that omits name is not marked. A filled port expression does
// not count as a device name. The port notice is separate and is not
// consulted here. The notice only names the device and side and never
// changes it.
type missingAudioDeviceName struct {
	ID   string
	Side string
}

// audiosWithoutDeviceName lists PipeWire and PulseAudio input and output
// elements that fill name with a blank value. A guest with no audio device,
// and a side that omits name, are not marked. name on another backend, on
// the audio element itself, or on a nested child, is not this device name.
// A definition that cannot be parsed is not marked, so a lookup failure is
// not shown as an empty device name. The result never changes a device.
func audiosWithoutDeviceName(domainXML string) []missingAudioDeviceName {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Audios []struct {
				ID    string `xml:"id,attr"`
				Type  string `xml:"type,attr"`
				Input *struct {
					Name *string `xml:"name,attr"`
				} `xml:"input"`
				Output *struct {
					Name *string `xml:"name,attr"`
				} `xml:"output"`
			} `xml:"audio"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingAudioDeviceName
	for _, audio := range domain.Devices.Audios {
		kind := strings.ToLower(strings.TrimSpace(audio.Type))
		if kind != "pipewire" && kind != "pulseaudio" {
			continue
		}
		id := strings.TrimSpace(audio.ID)
		if audio.Input != nil && audio.Input.Name != nil && strings.TrimSpace(*audio.Input.Name) == "" {
			out = append(out, missingAudioDeviceName{ID: id, Side: "input"})
		}
		if audio.Output != nil && audio.Output.Name != nil && strings.TrimSpace(*audio.Output.Name) == "" {
			out = append(out, missingAudioDeviceName{ID: id, Side: "output"})
		}
	}
	return out
}
