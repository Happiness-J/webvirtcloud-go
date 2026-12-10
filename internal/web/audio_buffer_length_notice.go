package web

import (
	"encoding/xml"
	"strings"
)

// missingAudioBufferLength is one input or output of an audio device whose
// bufferLength attribute is present but empty or not a non-negative integer.
// That side then has no usable buffer length. A side that omits bufferLength
// is not marked. A filled audio type does not count as a length. The audio
// type notice is separate and is not consulted here. The notice only names
// the device and side and never changes it.
type missingAudioBufferLength struct {
	ID   string
	Side string
}

// audiosWithoutBufferLength lists audio input and output elements that fill
// bufferLength with a blank value or a value that is not a non-negative
// integer. A guest with no audio device, and a side that omits bufferLength,
// are not marked. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an invalid buffer length. The result never
// changes a device.
func audiosWithoutBufferLength(domainXML string) []missingAudioBufferLength {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Audios []struct {
				ID    string `xml:"id,attr"`
				Input *struct {
					BufferLength *string `xml:"bufferLength,attr"`
				} `xml:"input"`
				Output *struct {
					BufferLength *string `xml:"bufferLength,attr"`
				} `xml:"output"`
			} `xml:"audio"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingAudioBufferLength
	for _, audio := range domain.Devices.Audios {
		id := strings.TrimSpace(audio.ID)
		if audio.Input != nil && audio.Input.BufferLength != nil && !uint32Attribute(audio.Input.BufferLength) {
			out = append(out, missingAudioBufferLength{ID: id, Side: "input"})
		}
		if audio.Output != nil && audio.Output.BufferLength != nil && !uint32Attribute(audio.Output.BufferLength) {
			out = append(out, missingAudioBufferLength{ID: id, Side: "output"})
		}
	}
	return out
}
