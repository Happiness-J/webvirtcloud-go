package web

import (
	"encoding/xml"
	"strings"
)

// missingAudioSampleChannels is one input or output of an audio device whose
// settings channels attribute is present but empty or not a non-negative
// integer. That side then has no usable sample channels. A side that omits
// settings, or a settings element that omits channels, is not marked. A
// filled voices count does not count as sample channels. The voices notice
// is separate and is not consulted here. The notice only names the device
// and side and never changes it.
type missingAudioSampleChannels struct {
	ID   string
	Side string
}

type audioChannelSettings struct {
	Channels *string `xml:"channels,attr"`
}

type audioChannelSide struct {
	Settings *audioChannelSettings `xml:"settings"`
}

// audiosWithoutSampleChannels lists audio input and output elements that
// fill settings channels with a blank value or a value that is not a
// non-negative integer. A guest with no audio device, a side that omits
// settings, and a settings element that omits channels are not marked. A
// definition that cannot be parsed is not marked, so a lookup failure is not
// shown as invalid sample channels. The result never changes a device.
func audiosWithoutSampleChannels(domainXML string) []missingAudioSampleChannels {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Audios []struct {
				ID     string            `xml:"id,attr"`
				Input  *audioChannelSide `xml:"input"`
				Output *audioChannelSide `xml:"output"`
			} `xml:"audio"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingAudioSampleChannels
	for _, audio := range domain.Devices.Audios {
		id := strings.TrimSpace(audio.ID)
		if sideWithoutSampleChannels(audio.Input) {
			out = append(out, missingAudioSampleChannels{ID: id, Side: "input"})
		}
		if sideWithoutSampleChannels(audio.Output) {
			out = append(out, missingAudioSampleChannels{ID: id, Side: "output"})
		}
	}
	return out
}

func sideWithoutSampleChannels(side *audioChannelSide) bool {
	if side == nil || side.Settings == nil || side.Settings.Channels == nil {
		return false
	}
	return !uint32Attribute(side.Settings.Channels)
}
