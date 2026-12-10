package web

import (
	"encoding/xml"
	"strings"
)

// missingAudioSampleFormat is one input or output of an audio device whose
// settings format attribute is present but empty or not s8, u8, s16, u16,
// s32, u32, or f32. That side then has no usable sample format. A side that
// omits settings, or a settings element that omits format, is not marked. A
// filled sample-channel count does not count as a sample format. The sample
// channels notice is separate and is not consulted here. The notice only
// names the device and side and never changes it.
type missingAudioSampleFormat struct {
	ID   string
	Side string
}

type audioFormatSettings struct {
	Format *string `xml:"format,attr"`
}

type audioFormatSide struct {
	Settings *audioFormatSettings `xml:"settings"`
}

// audiosWithoutSampleFormat lists audio input and output elements that fill
// settings format with a blank value or a value other than s8, u8, s16, u16,
// s32, u32, or f32. A guest with no audio device, a side that omits settings,
// and a settings element that omits format are not marked. A definition that
// cannot be parsed is not marked, so a lookup failure is not shown as an
// invalid sample format. The result never changes a device.
func audiosWithoutSampleFormat(domainXML string) []missingAudioSampleFormat {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Audios []struct {
				ID     string           `xml:"id,attr"`
				Input  *audioFormatSide `xml:"input"`
				Output *audioFormatSide `xml:"output"`
			} `xml:"audio"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingAudioSampleFormat
	for _, audio := range domain.Devices.Audios {
		id := strings.TrimSpace(audio.ID)
		if sideWithoutSampleFormat(audio.Input) {
			out = append(out, missingAudioSampleFormat{ID: id, Side: "input"})
		}
		if sideWithoutSampleFormat(audio.Output) {
			out = append(out, missingAudioSampleFormat{ID: id, Side: "output"})
		}
	}
	return out
}

func sideWithoutSampleFormat(side *audioFormatSide) bool {
	if side == nil || side.Settings == nil || side.Settings.Format == nil {
		return false
	}
	return !audioSampleFormat(*side.Settings.Format)
}

func audioSampleFormat(value string) bool {
	switch value {
	case "s8", "u8", "s16", "u16", "s32", "u32", "f32":
		return true
	default:
		return false
	}
}
