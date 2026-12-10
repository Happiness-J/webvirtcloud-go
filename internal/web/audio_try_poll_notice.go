package web

import (
	"encoding/xml"
	"strings"
)

// missingAudioTryPoll is one input or output of an audio device whose
// tryPoll attribute is present but empty or not yes or no. That side then
// has no usable polling switch. A side that omits tryPoll is not marked. A
// filled audio type does not count as a polling switch. The audio type
// notice is separate and is not consulted here. The notice only names the
// device and side and never changes it.
type missingAudioTryPoll struct {
	ID   string
	Side string
}

// audiosWithoutTryPoll lists audio input and output elements that fill
// tryPoll with a blank value or a value other than yes or no. A guest with
// no audio device, and a side that omits tryPoll, are not marked. A
// definition that cannot be parsed is not marked, so a lookup failure is
// not shown as an invalid polling switch. The result never changes a device.
func audiosWithoutTryPoll(domainXML string) []missingAudioTryPoll {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Audios []struct {
				ID    string `xml:"id,attr"`
				Input *struct {
					TryPoll *string `xml:"tryPoll,attr"`
				} `xml:"input"`
				Output *struct {
					TryPoll *string `xml:"tryPoll,attr"`
				} `xml:"output"`
			} `xml:"audio"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingAudioTryPoll
	for _, audio := range domain.Devices.Audios {
		id := strings.TrimSpace(audio.ID)
		if audio.Input != nil && audio.Input.TryPoll != nil && !yesNoAttribute(audio.Input.TryPoll) {
			out = append(out, missingAudioTryPoll{ID: id, Side: "input"})
		}
		if audio.Output != nil && audio.Output.TryPoll != nil && !yesNoAttribute(audio.Output.TryPoll) {
			out = append(out, missingAudioTryPoll{ID: id, Side: "output"})
		}
	}
	return out
}
