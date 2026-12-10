package web

import (
	"encoding/xml"
	"strings"
)

// missingAudioStreamName is one PipeWire or PulseAudio input or output whose
// streamName attribute is present but empty. That side then has no usable
// stream name. A side that omits streamName is not marked. A filled port
// expression does not count as a stream name. The port notice is separate
// and is not consulted here. The notice only names the device and side and
// never changes it.
type missingAudioStreamName struct {
	ID   string
	Side string
}

// audiosWithoutStreamName lists PipeWire and PulseAudio input and output
// elements that fill streamName with a blank value. A guest with no audio
// device, and a side that omits streamName, are not marked. streamName on
// another backend, on the audio element itself, or on a nested child, is
// not this stream name. A definition that cannot be parsed is not marked,
// so a lookup failure is not shown as an empty stream name. The result
// never changes a device.
func audiosWithoutStreamName(domainXML string) []missingAudioStreamName {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Audios []struct {
				ID    string `xml:"id,attr"`
				Type  string `xml:"type,attr"`
				Input *struct {
					StreamName *string `xml:"streamName,attr"`
				} `xml:"input"`
				Output *struct {
					StreamName *string `xml:"streamName,attr"`
				} `xml:"output"`
			} `xml:"audio"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingAudioStreamName
	for _, audio := range domain.Devices.Audios {
		kind := strings.ToLower(strings.TrimSpace(audio.Type))
		if kind != "pipewire" && kind != "pulseaudio" {
			continue
		}
		id := strings.TrimSpace(audio.ID)
		if audio.Input != nil && audio.Input.StreamName != nil && strings.TrimSpace(*audio.Input.StreamName) == "" {
			out = append(out, missingAudioStreamName{ID: id, Side: "input"})
		}
		if audio.Output != nil && audio.Output.StreamName != nil && strings.TrimSpace(*audio.Output.StreamName) == "" {
			out = append(out, missingAudioStreamName{ID: id, Side: "output"})
		}
	}
	return out
}
