package web

import (
	"encoding/xml"
	"strings"
)

// missingAudioLatency is one PipeWire or PulseAudio input or output whose
// latency attribute is present but empty or not a non-negative integer. That
// side then has no usable latency. A side that omits latency is not marked.
// A filled port expression does not count as latency. The port notice is
// separate and is not consulted here. The notice only names the device and
// side and never changes it.
type missingAudioLatency struct {
	ID   string
	Side string
}

// audiosWithoutLatency lists PipeWire and PulseAudio input and output
// elements that fill latency with a blank value or a value that is not a
// non-negative integer. A guest with no audio device, and a side that omits
// latency, are not marked. latency on another backend, on the audio element
// itself, or on a nested child, is not this latency. A definition that
// cannot be parsed is not marked, so a lookup failure is not shown as an
// invalid latency. The result never changes a device.
func audiosWithoutLatency(domainXML string) []missingAudioLatency {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Audios []struct {
				ID    string `xml:"id,attr"`
				Type  string `xml:"type,attr"`
				Input *struct {
					Latency *string `xml:"latency,attr"`
				} `xml:"input"`
				Output *struct {
					Latency *string `xml:"latency,attr"`
				} `xml:"output"`
			} `xml:"audio"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingAudioLatency
	for _, audio := range domain.Devices.Audios {
		kind := strings.ToLower(strings.TrimSpace(audio.Type))
		if kind != "pipewire" && kind != "pulseaudio" {
			continue
		}
		id := strings.TrimSpace(audio.ID)
		if audio.Input != nil && audio.Input.Latency != nil && !uint32Attribute(audio.Input.Latency) {
			out = append(out, missingAudioLatency{ID: id, Side: "input"})
		}
		if audio.Output != nil && audio.Output.Latency != nil && !uint32Attribute(audio.Output.Latency) {
			out = append(out, missingAudioLatency{ID: id, Side: "output"})
		}
	}
	return out
}
