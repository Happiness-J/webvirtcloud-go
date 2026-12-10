package web

import (
	"encoding/xml"
	"strings"
)

// missingAudioRecordPath is one file audio device whose path attribute is
// present but empty or not an absolute path. The device then has no usable
// recording path. A device that omits path is not marked. A filled SDL
// driver does not count as a recording path. The SDL driver notice is
// separate and is not consulted here. The notice only names the device and
// never changes it.
type missingAudioRecordPath struct {
	ID string
}

// audiosWithoutRecordPath lists file audio devices that fill path with a
// blank value or a value that is not an absolute path. A guest with no
// audio device, and a device that omits path, are not marked. path on
// another backend, or on an input or output element, is not this recording
// path. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as an invalid recording path. The result never
// changes a device.
func audiosWithoutRecordPath(domainXML string) []missingAudioRecordPath {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Audios []struct {
				ID   string  `xml:"id,attr"`
				Type string  `xml:"type,attr"`
				Path *string `xml:"path,attr"`
			} `xml:"audio"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingAudioRecordPath
	for _, audio := range domain.Devices.Audios {
		if !strings.EqualFold(strings.TrimSpace(audio.Type), "file") || audio.Path == nil || absolutePathAttribute(audio.Path) {
			continue
		}
		out = append(out, missingAudioRecordPath{ID: strings.TrimSpace(audio.ID)})
	}
	return out
}
