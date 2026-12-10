package web

import (
	"encoding/xml"
	"strings"
)

// missingAudioVoices is one input or output of an audio device whose voices
// attribute is present but empty or not a non-negative integer. That side
// then has no usable voice count. A side that omits voices is not marked. A
// filled audio type does not count as a count. The audio type notice is
// separate and is not consulted here. The notice only names the device and
// side and never changes it.
type missingAudioVoices struct {
	ID   string
	Side string
}

// audiosWithoutVoices lists audio input and output elements that fill voices
// with a blank value or a value that is not a non-negative integer. A guest
// with no audio device, and a side that omits voices, are not marked. A
// definition that cannot be parsed is not marked, so a lookup failure is not
// shown as an invalid voice count. The result never changes a device.
func audiosWithoutVoices(domainXML string) []missingAudioVoices {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Audios []struct {
				ID    string `xml:"id,attr"`
				Input *struct {
					Voices *string `xml:"voices,attr"`
				} `xml:"input"`
				Output *struct {
					Voices *string `xml:"voices,attr"`
				} `xml:"output"`
			} `xml:"audio"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingAudioVoices
	for _, audio := range domain.Devices.Audios {
		id := strings.TrimSpace(audio.ID)
		if audio.Input != nil && audio.Input.Voices != nil && !uint32Attribute(audio.Input.Voices) {
			out = append(out, missingAudioVoices{ID: id, Side: "input"})
		}
		if audio.Output != nil && audio.Output.Voices != nil && !uint32Attribute(audio.Output.Voices) {
			out = append(out, missingAudioVoices{ID: id, Side: "output"})
		}
	}
	return out
}
