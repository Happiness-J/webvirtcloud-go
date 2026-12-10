package web

import (
	"encoding/xml"
	"strings"
)

// missingAudioExclusive is one OSS audio device whose exclusive attribute is
// present but empty or not yes or no. The device then has no usable exclusive
// access switch. A device that omits exclusive is not marked. A filled polling
// switch does not count as exclusive access. The polling notice is separate
// and is not consulted here. The notice only names the device and never
// changes it.
type missingAudioExclusive struct {
	ID string
}

// audiosWithoutExclusive lists OSS audio devices that fill exclusive with a
// blank value or a value other than yes or no. A guest with no audio device,
// and a device that omits exclusive, are not marked. exclusive on another
// backend, or on an input or output element, is not this switch. A definition
// that cannot be parsed is not marked, so a lookup failure is not shown as an
// invalid exclusive access switch. The result never changes a device.
func audiosWithoutExclusive(domainXML string) []missingAudioExclusive {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Audios []struct {
				ID        string  `xml:"id,attr"`
				Type      string  `xml:"type,attr"`
				Exclusive *string `xml:"exclusive,attr"`
			} `xml:"audio"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingAudioExclusive
	for _, audio := range domain.Devices.Audios {
		if !strings.EqualFold(strings.TrimSpace(audio.Type), "oss") || audio.Exclusive == nil || yesNoAttribute(audio.Exclusive) {
			continue
		}
		out = append(out, missingAudioExclusive{ID: strings.TrimSpace(audio.ID)})
	}
	return out
}
