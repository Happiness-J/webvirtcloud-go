package web

import (
	"encoding/xml"
	"strings"
)

// missingAudioServerName is one JACK input or output, or one PulseAudio
// audio element, whose serverName attribute is present but empty. That
// device then has no usable service name. A side that omits serverName is
// not marked. A filled SDL driver does not count as a service name. The SDL
// driver notice is separate and is not consulted here. The notice only names
// the device and side and never changes it.
type missingAudioServerName struct {
	ID   string
	Side string
}

// audiosWithoutServerName lists JACK input and output elements, and
// PulseAudio audio elements, that fill serverName with a blank value. A
// guest with no audio device, and a side that omits serverName, are not
// marked. serverName on another backend, or on a nested child, is not this
// name. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as an empty service name. The result never changes a
// device.
func audiosWithoutServerName(domainXML string) []missingAudioServerName {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Audios []struct {
				ID     string  `xml:"id,attr"`
				Type   string  `xml:"type,attr"`
				Server *string `xml:"serverName,attr"`
				Input  *struct {
					Server *string `xml:"serverName,attr"`
				} `xml:"input"`
				Output *struct {
					Server *string `xml:"serverName,attr"`
				} `xml:"output"`
			} `xml:"audio"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingAudioServerName
	for _, audio := range domain.Devices.Audios {
		kind := strings.ToLower(strings.TrimSpace(audio.Type))
		id := strings.TrimSpace(audio.ID)
		switch kind {
		case "jack":
			if audio.Input != nil && audio.Input.Server != nil && strings.TrimSpace(*audio.Input.Server) == "" {
				out = append(out, missingAudioServerName{ID: id, Side: "input"})
			}
			if audio.Output != nil && audio.Output.Server != nil && strings.TrimSpace(*audio.Output.Server) == "" {
				out = append(out, missingAudioServerName{ID: id, Side: "output"})
			}
		case "pulseaudio":
			if audio.Server != nil && strings.TrimSpace(*audio.Server) == "" {
				out = append(out, missingAudioServerName{ID: id, Side: "audio"})
			}
		}
	}
	return out
}
