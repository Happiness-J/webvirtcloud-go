package web

import (
	"encoding/xml"
	"path"
	"strings"
)

// missingAudioRuntimeDir is one PipeWire audio device whose runtimeDir
// attribute is present but empty or not an absolute path. The device then
// has no usable runtime directory. A device that omits runtimeDir is not
// marked. A filled audio type does not count as a runtime directory. The
// audio type notice is separate and is not consulted here. The notice only
// names the device and never changes it.
type missingAudioRuntimeDir struct {
	ID string
}

// audiosWithoutRuntimeDir lists PipeWire audio devices that fill runtimeDir
// with a blank value or a value that is not an absolute path. A guest with
// no audio device, and a device that omits runtimeDir, are not marked.
// runtimeDir on another backend, or on an input or output element, is not
// this directory. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an invalid runtime directory. The result
// never changes a device.
func audiosWithoutRuntimeDir(domainXML string) []missingAudioRuntimeDir {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Audios []struct {
				ID         string  `xml:"id,attr"`
				Type       string  `xml:"type,attr"`
				RuntimeDir *string `xml:"runtimeDir,attr"`
			} `xml:"audio"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingAudioRuntimeDir
	for _, audio := range domain.Devices.Audios {
		if !strings.EqualFold(strings.TrimSpace(audio.Type), "pipewire") || audio.RuntimeDir == nil || absolutePathAttribute(audio.RuntimeDir) {
			continue
		}
		out = append(out, missingAudioRuntimeDir{ID: strings.TrimSpace(audio.ID)})
	}
	return out
}

func absolutePathAttribute(value *string) bool {
	if value == nil {
		return false
	}
	text := *value
	return text != "" && text == strings.TrimSpace(text) && path.IsAbs(text) && !strings.ContainsAny(text, "\r\n")
}
