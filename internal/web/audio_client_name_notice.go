package web

import (
	"encoding/xml"
	"strings"
)

// missingAudioClientName is one JACK input or output whose clientName
// attribute is present but empty. That device then has no usable client
// name. A side that omits clientName is not marked. A filled SDL driver
// does not count as a client name. The SDL driver notice is separate and
// is not consulted here. The notice only names the device and side and
// never changes it.
type missingAudioClientName struct {
	ID   string
	Side string
}

// audiosWithoutClientName lists JACK input and output elements that fill
// clientName with a blank value. A guest with no audio device, and a side
// that omits clientName, are not marked. clientName on another backend, or
// on a nested child, is not this name. A definition that cannot be parsed
// is not marked, so a lookup failure is not shown as an empty client name.
// The result never changes a device.
func audiosWithoutClientName(domainXML string) []missingAudioClientName {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Audios []struct {
				ID    string `xml:"id,attr"`
				Type  string `xml:"type,attr"`
				Input *struct {
					Client *string `xml:"clientName,attr"`
				} `xml:"input"`
				Output *struct {
					Client *string `xml:"clientName,attr"`
				} `xml:"output"`
			} `xml:"audio"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingAudioClientName
	for _, audio := range domain.Devices.Audios {
		if strings.ToLower(strings.TrimSpace(audio.Type)) != "jack" {
			continue
		}
		id := strings.TrimSpace(audio.ID)
		if audio.Input != nil && audio.Input.Client != nil && strings.TrimSpace(*audio.Input.Client) == "" {
			out = append(out, missingAudioClientName{ID: id, Side: "input"})
		}
		if audio.Output != nil && audio.Output.Client != nil && strings.TrimSpace(*audio.Output.Client) == "" {
			out = append(out, missingAudioClientName{ID: id, Side: "output"})
		}
	}
	return out
}
