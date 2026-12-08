package web

import (
	"encoding/xml"
	"strings"
)

// channelsWithoutTargetName reports that a readable definition has at least
// one channel whose target does not name the guest-side channel. The channel
// then has no guest-side name. The channel name, source, and target type are
// separate notices and are not consulted here. A guest with no channel is
// not marked. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as a missing target name. The result never changes a
// channel.
func channelsWithoutTargetName(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Channels []struct {
				Target struct {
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
	for _, channel := range parsed.Devices.Channels {
		if strings.TrimSpace(channel.Target.Name) == "" {
			return true
		}
	}
	return false
}
