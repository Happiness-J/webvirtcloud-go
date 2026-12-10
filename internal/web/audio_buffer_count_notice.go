package web

import (
	"encoding/xml"
	"strings"
)

// missingAudioBufferCount is one input or output of an audio device whose
// bufferCount attribute is present but empty or not a non-negative integer.
// That side then has no usable buffer count. A side that omits bufferCount
// is not marked. A filled buffer length does not count as a buffer count.
// The buffer length notice is separate and is not consulted here. The notice
// only names the device and side and never changes it.
type missingAudioBufferCount struct {
	ID   string
	Side string
}

// audiosWithoutBufferCount lists audio input and output elements that fill
// bufferCount with a blank value or a value that is not a non-negative
// integer. A guest with no audio device, and a side that omits bufferCount,
// are not marked. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an invalid buffer count. The result never
// changes a device.
func audiosWithoutBufferCount(domainXML string) []missingAudioBufferCount {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Audios []struct {
				ID    string `xml:"id,attr"`
				Input *struct {
					BufferCount *string `xml:"bufferCount,attr"`
				} `xml:"input"`
				Output *struct {
					BufferCount *string `xml:"bufferCount,attr"`
				} `xml:"output"`
			} `xml:"audio"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingAudioBufferCount
	for _, audio := range domain.Devices.Audios {
		id := strings.TrimSpace(audio.ID)
		if audio.Input != nil && audio.Input.BufferCount != nil && !uint32Attribute(audio.Input.BufferCount) {
			out = append(out, missingAudioBufferCount{ID: id, Side: "input"})
		}
		if audio.Output != nil && audio.Output.BufferCount != nil && !uint32Attribute(audio.Output.BufferCount) {
			out = append(out, missingAudioBufferCount{ID: id, Side: "output"})
		}
	}
	return out
}
