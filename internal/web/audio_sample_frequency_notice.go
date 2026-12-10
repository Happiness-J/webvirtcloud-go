package web

import (
	"encoding/xml"
	"strings"
)

// missingAudioSampleFrequency is one input or output of an audio device whose
// settings frequency attribute is present but empty or not a non-negative
// integer. That side then has no usable sample frequency. A side that omits
// settings, or a settings element that omits frequency, is not marked. A
// filled buffer length does not count as a frequency. The buffer length
// notice is separate and is not consulted here. The notice only names the
// device and side and never changes it.
type missingAudioSampleFrequency struct {
	ID   string
	Side string
}

type audioSampleSettings struct {
	Frequency *string `xml:"frequency,attr"`
}

type audioSampleSide struct {
	Settings *audioSampleSettings `xml:"settings"`
}

// audiosWithoutSampleFrequency lists audio input and output elements that
// fill settings frequency with a blank value or a value that is not a
// non-negative integer. A guest with no audio device, a side that omits
// settings, and a settings element that omits frequency are not marked. A
// definition that cannot be parsed is not marked, so a lookup failure is not
// shown as an invalid sample frequency. The result never changes a device.
func audiosWithoutSampleFrequency(domainXML string) []missingAudioSampleFrequency {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Audios []struct {
				ID     string           `xml:"id,attr"`
				Input  *audioSampleSide `xml:"input"`
				Output *audioSampleSide `xml:"output"`
			} `xml:"audio"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingAudioSampleFrequency
	for _, audio := range domain.Devices.Audios {
		id := strings.TrimSpace(audio.ID)
		if sideWithoutSampleFrequency(audio.Input) {
			out = append(out, missingAudioSampleFrequency{ID: id, Side: "input"})
		}
		if sideWithoutSampleFrequency(audio.Output) {
			out = append(out, missingAudioSampleFrequency{ID: id, Side: "output"})
		}
	}
	return out
}

func sideWithoutSampleFrequency(side *audioSampleSide) bool {
	if side == nil || side.Settings == nil || side.Settings.Frequency == nil {
		return false
	}
	return !uint32Attribute(side.Settings.Frequency)
}
