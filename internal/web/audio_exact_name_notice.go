package web

import (
	"encoding/xml"
	"strings"
)

// missingAudioExactName is one JACK input or output whose exactName
// attribute is present but empty or not yes or no. That side then has no
// usable exact-name switch. A side that omits exactName is not marked. A
// filled port expression does not count as an exact-name switch. The port
// notice is separate and is not consulted here. The notice only names the
// device and side and never changes it.
type missingAudioExactName struct {
	ID   string
	Side string
}

// audiosWithoutExactName lists JACK input and output elements that fill
// exactName with a blank value or a value other than yes or no. A guest
// with no audio device, and a side that omits exactName, are not marked.
// exactName on another backend, on the audio element itself, or on a nested
// child, is not this switch. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as an invalid exact name. The
// result never changes a device.
func audiosWithoutExactName(domainXML string) []missingAudioExactName {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Audios []struct {
				ID    string `xml:"id,attr"`
				Type  string `xml:"type,attr"`
				Input *struct {
					Exact *string `xml:"exactName,attr"`
				} `xml:"input"`
				Output *struct {
					Exact *string `xml:"exactName,attr"`
				} `xml:"output"`
			} `xml:"audio"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingAudioExactName
	for _, audio := range domain.Devices.Audios {
		if strings.ToLower(strings.TrimSpace(audio.Type)) != "jack" {
			continue
		}
		id := strings.TrimSpace(audio.ID)
		if audio.Input != nil && audio.Input.Exact != nil && !yesNoAttribute(audio.Input.Exact) {
			out = append(out, missingAudioExactName{ID: id, Side: "input"})
		}
		if audio.Output != nil && audio.Output.Exact != nil && !yesNoAttribute(audio.Output.Exact) {
			out = append(out, missingAudioExactName{ID: id, Side: "output"})
		}
	}
	return out
}
