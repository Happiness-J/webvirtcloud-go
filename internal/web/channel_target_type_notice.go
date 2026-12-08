package web

import (
	"encoding/xml"
	"strings"
)

// channelsWithoutTargetType reports that a readable definition has at least
// one channel whose target type is not virtio, guestfwd, or xen. The channel
// then uses the default target. The channel name is a separate notice and is
// not consulted here. A guest with no channel is not marked. A definition
// that cannot be parsed is not marked, so a lookup failure is not shown as a
// missing target type. The result never changes a channel.
func channelsWithoutTargetType(xmlText string) bool {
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
	if len(parsed.Devices.Channels) == 0 {
		return false
	}
	known := map[string]bool{"virtio": true, "guestfwd": true, "xen": true}
	for _, channel := range parsed.Devices.Channels {
		if !known[strings.ToLower(strings.TrimSpace(channel.Target.Type))] {
			return true
		}
	}
	return false
}
