package web

import (
	"encoding/xml"
	"strings"
)

// missingAudioBufferCountBackend is one CoreAudio, OSS, or SDL input or
// output whose bufferCount attribute is present but empty or not a
// non-negative integer. That side then has no usable buffer count on a
// backend that accepts the attribute. A side that omits bufferCount is not
// marked. bufferCount on another backend is not this notice. The general
// buffer-count notice is separate and is not consulted here. The notice only
// names the device and side and never changes it.
type missingAudioBufferCountBackend struct {
	ID   string
	Side string
}

// audiosWithoutBufferCountBackend lists CoreAudio, OSS, and SDL input and
// output elements that fill bufferCount with a blank value or a value that
// is not a non-negative integer. A guest with no audio device, and a side
// that omits bufferCount, are not marked. bufferCount on another backend, on
// the audio element itself, or on a nested child, is not this count. A
// definition that cannot be parsed is not marked, so a lookup failure is not
// shown as an invalid buffer count. The result never changes a device.
func audiosWithoutBufferCountBackend(domainXML string) []missingAudioBufferCountBackend {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Audios []struct {
				ID    string `xml:"id,attr"`
				Type  string `xml:"type,attr"`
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
	var out []missingAudioBufferCountBackend
	for _, audio := range domain.Devices.Audios {
		kind := strings.ToLower(strings.TrimSpace(audio.Type))
		if kind != "coreaudio" && kind != "oss" && kind != "sdl" {
			continue
		}
		id := strings.TrimSpace(audio.ID)
		if audio.Input != nil && audio.Input.BufferCount != nil && !uint32Attribute(audio.Input.BufferCount) {
			out = append(out, missingAudioBufferCountBackend{ID: id, Side: "input"})
		}
		if audio.Output != nil && audio.Output.BufferCount != nil && !uint32Attribute(audio.Output.BufferCount) {
			out = append(out, missingAudioBufferCountBackend{ID: id, Side: "output"})
		}
	}
	return out
}
