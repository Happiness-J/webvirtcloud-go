package web

import (
	"encoding/xml"
	"strings"
)

// channelsWithoutName reports that a readable definition has at least one
// virtio channel whose target does not name the channel. The channel then
// has no recognizable name. Whether a virtio serial channel exists is a
// separate notice and is not consulted here. A guest with no virtio channel
// is not marked. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as a missing name. The result never changes
// a channel.
func channelsWithoutName(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Channels []struct {
				Target struct {
					Type string `xml:"type,attr"`
					Name string `xml:"name,attr"`
				} `xml:"target"`
			} `xml:"channel"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, channel := range parsed.Devices.Channels {
		if !strings.EqualFold(strings.TrimSpace(channel.Target.Type), "virtio") {
			continue
		}
		if strings.TrimSpace(channel.Target.Name) == "" {
			return true
		}
	}
	return false
}
