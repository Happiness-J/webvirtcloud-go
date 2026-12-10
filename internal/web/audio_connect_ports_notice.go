package web

import (
	"encoding/xml"
	"strings"
)

// missingAudioConnectPorts is one JACK input or output whose connectPorts
// attribute is present but empty. That device then has no usable port
// expression. A side that omits connectPorts is not marked. A filled SDL
// driver does not count as a port expression. The SDL driver notice is
// separate and is not consulted here. The notice only names the device and
// side and never changes it.
type missingAudioConnectPorts struct {
	ID   string
	Side string
}

// audiosWithoutConnectPorts lists JACK input and output elements that fill
// connectPorts with a blank value. A guest with no audio device, and a side
// that omits connectPorts, are not marked. connectPorts on another backend,
// or on a nested child, is not this expression. A definition that cannot be
// parsed is not marked, so a lookup failure is not shown as an empty port
// expression. The result never changes a device.
func audiosWithoutConnectPorts(domainXML string) []missingAudioConnectPorts {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Audios []struct {
				ID    string `xml:"id,attr"`
				Type  string `xml:"type,attr"`
				Input *struct {
					Ports *string `xml:"connectPorts,attr"`
				} `xml:"input"`
				Output *struct {
					Ports *string `xml:"connectPorts,attr"`
				} `xml:"output"`
			} `xml:"audio"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingAudioConnectPorts
	for _, audio := range domain.Devices.Audios {
		if strings.ToLower(strings.TrimSpace(audio.Type)) != "jack" {
			continue
		}
		id := strings.TrimSpace(audio.ID)
		if audio.Input != nil && audio.Input.Ports != nil && strings.TrimSpace(*audio.Input.Ports) == "" {
			out = append(out, missingAudioConnectPorts{ID: id, Side: "input"})
		}
		if audio.Output != nil && audio.Output.Ports != nil && strings.TrimSpace(*audio.Output.Ports) == "" {
			out = append(out, missingAudioConnectPorts{ID: id, Side: "output"})
		}
	}
	return out
}
