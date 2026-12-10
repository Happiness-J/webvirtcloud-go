package web

import (
	"encoding/xml"
	"strings"
)

// missingAudioDeviceNode is one input or output of an ALSA or OSS audio
// device whose dev attribute is present but empty or not an absolute path.
// That side then has no usable device node. A side that omits dev is not
// marked. A filled SDL driver does not count as a device node. The SDL
// driver notice is separate and is not consulted here. The notice only
// names the device and side and never changes it.
type missingAudioDeviceNode struct {
	ID   string
	Side string
}

// audiosWithoutDeviceNode lists ALSA and OSS audio input and output elements
// that fill dev with a blank value or a value that is not an absolute path.
// A guest with no audio device, and a side that omits dev, are not marked.
// dev on another backend, or on the audio element itself, is not this node.
// A definition that cannot be parsed is not marked, so a lookup failure is
// not shown as an invalid device node. The result never changes a device.
func audiosWithoutDeviceNode(domainXML string) []missingAudioDeviceNode {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Audios []struct {
				ID    string `xml:"id,attr"`
				Type  string `xml:"type,attr"`
				Input *struct {
					Dev *string `xml:"dev,attr"`
				} `xml:"input"`
				Output *struct {
					Dev *string `xml:"dev,attr"`
				} `xml:"output"`
			} `xml:"audio"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingAudioDeviceNode
	for _, audio := range domain.Devices.Audios {
		kind := strings.ToLower(strings.TrimSpace(audio.Type))
		if kind != "alsa" && kind != "oss" {
			continue
		}
		id := strings.TrimSpace(audio.ID)
		if audio.Input != nil && audio.Input.Dev != nil && !absolutePathAttribute(audio.Input.Dev) {
			out = append(out, missingAudioDeviceNode{ID: id, Side: "input"})
		}
		if audio.Output != nil && audio.Output.Dev != nil && !absolutePathAttribute(audio.Output.Dev) {
			out = append(out, missingAudioDeviceNode{ID: id, Side: "output"})
		}
	}
	return out
}
