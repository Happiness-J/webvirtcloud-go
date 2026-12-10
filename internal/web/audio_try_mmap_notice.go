package web

import (
	"encoding/xml"
	"strings"
)

// missingAudioTryMMap is one OSS audio device whose tryMMap attribute is
// present but empty or not yes or no. The device then has no usable memory
// mapping switch. A device that omits tryMMap is not marked. A filled polling
// switch does not count as a memory mapping switch. The polling notice is
// separate and is not consulted here. The notice only names the device and
// never changes it.
type missingAudioTryMMap struct {
	ID string
}

// audiosWithoutTryMMap lists OSS audio devices that fill tryMMap with a blank
// value or a value other than yes or no. A guest with no audio device, and a
// device that omits tryMMap, are not marked. tryMMap on another backend, or
// on an input or output element, is not this switch. A definition that cannot
// be parsed is not marked, so a lookup failure is not shown as an invalid
// memory mapping switch. The result never changes a device.
func audiosWithoutTryMMap(domainXML string) []missingAudioTryMMap {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Audios []struct {
				ID      string  `xml:"id,attr"`
				Type    string  `xml:"type,attr"`
				TryMMap *string `xml:"tryMMap,attr"`
			} `xml:"audio"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingAudioTryMMap
	for _, audio := range domain.Devices.Audios {
		if !strings.EqualFold(strings.TrimSpace(audio.Type), "oss") || audio.TryMMap == nil || yesNoAttribute(audio.TryMMap) {
			continue
		}
		out = append(out, missingAudioTryMMap{ID: strings.TrimSpace(audio.ID)})
	}
	return out
}
