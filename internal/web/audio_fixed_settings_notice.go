package web

import (
	"encoding/xml"
	"strings"
)

// missingAudioFixedSettings is one input or output of an audio device whose
// fixedSettings attribute is present but empty or not yes or no. That side
// then has no usable fixed-settings switch. A side that omits fixedSettings
// is not marked. A filled audio type does not count as a switch. The audio
// type notice is separate and is not consulted here. The notice only names
// the device and side and never changes it.
type missingAudioFixedSettings struct {
	ID   string
	Side string
}

// audiosWithoutFixedSettings lists audio input and output elements that fill
// fixedSettings with a blank value or a value other than yes or no. A guest
// with no audio device, and a side that omits fixedSettings, are not marked.
// A definition that cannot be parsed is not marked, so a lookup failure is
// not shown as an invalid fixed-settings switch. The result never changes
// a device.
func audiosWithoutFixedSettings(domainXML string) []missingAudioFixedSettings {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Audios []struct {
				ID    string `xml:"id,attr"`
				Input *struct {
					FixedSettings *string `xml:"fixedSettings,attr"`
				} `xml:"input"`
				Output *struct {
					FixedSettings *string `xml:"fixedSettings,attr"`
				} `xml:"output"`
			} `xml:"audio"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingAudioFixedSettings
	for _, audio := range domain.Devices.Audios {
		id := strings.TrimSpace(audio.ID)
		if audio.Input != nil && audio.Input.FixedSettings != nil && !yesNoAttribute(audio.Input.FixedSettings) {
			out = append(out, missingAudioFixedSettings{ID: id, Side: "input"})
		}
		if audio.Output != nil && audio.Output.FixedSettings != nil && !yesNoAttribute(audio.Output.FixedSettings) {
			out = append(out, missingAudioFixedSettings{ID: id, Side: "output"})
		}
	}
	return out
}
