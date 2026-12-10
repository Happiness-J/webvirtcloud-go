package web

import (
	"encoding/xml"
	"strings"
)

// missingAudioMixingEngine is one input or output of an audio device whose
// mixingEngine attribute is present but empty or not yes or no. That side
// then has no usable mixing switch. A side that omits mixingEngine is not
// marked. A filled audio type does not count as a switch. The audio type
// notice is separate and is not consulted here. The notice only names the
// device and side and never changes it.
type missingAudioMixingEngine struct {
	ID   string
	Side string
}

// audiosWithoutMixingEngine lists audio input and output elements that fill
// mixingEngine with a blank value or a value other than yes or no. A guest
// with no audio device, and a side that omits mixingEngine, are not marked.
// A definition that cannot be parsed is not marked, so a lookup failure is
// not shown as an invalid mixing switch. The result never changes a device.
func audiosWithoutMixingEngine(domainXML string) []missingAudioMixingEngine {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Audios []struct {
				ID    string `xml:"id,attr"`
				Input *struct {
					MixingEngine *string `xml:"mixingEngine,attr"`
				} `xml:"input"`
				Output *struct {
					MixingEngine *string `xml:"mixingEngine,attr"`
				} `xml:"output"`
			} `xml:"audio"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingAudioMixingEngine
	for _, audio := range domain.Devices.Audios {
		id := strings.TrimSpace(audio.ID)
		if audio.Input != nil && audio.Input.MixingEngine != nil && !yesNoAttribute(audio.Input.MixingEngine) {
			out = append(out, missingAudioMixingEngine{ID: id, Side: "input"})
		}
		if audio.Output != nil && audio.Output.MixingEngine != nil && !yesNoAttribute(audio.Output.MixingEngine) {
			out = append(out, missingAudioMixingEngine{ID: id, Side: "output"})
		}
	}
	return out
}

func yesNoAttribute(value *string) bool {
	if value == nil {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(*value)) {
	case "yes", "no":
		return true
	default:
		return false
	}
}
