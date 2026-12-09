package web

import (
	"encoding/xml"
	"strings"
)

// channelsWithoutSourceMode reports that a readable definition has at least
// one channel with a source element whose mode is blank or not bind,
// connect, or server. The channel then has no usable source mode. A channel
// without a source element is not marked. The channel type is not consulted
// here. A guest with no channel is not marked. A definition that cannot be
// parsed is not marked, so a lookup failure is not shown as an invalid mode.
// The result never changes the channel.
func channelsWithoutSourceMode(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Channels []struct {
				Source *struct {
					Mode string `xml:"mode,attr"`
				} `xml:"source"`
			} `xml:"channel"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{"bind": true, "connect": true, "server": true}
	for _, channel := range parsed.Devices.Channels {
		if channel.Source != nil && !known[strings.ToLower(strings.TrimSpace(channel.Source.Mode))] {
			return true
		}
	}
	return false
}
