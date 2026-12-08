package web

import (
	"encoding/xml"
	"strings"
)

// channelsWithoutSource reports that a readable definition has at least one
// channel whose type is not a known character-device source. The channel
// then uses the default source. The channel name and target type are
// separate notices and are not consulted here. A guest with no channel is
// not marked. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as a missing source. The result never changes a
// channel.
func channelsWithoutSource(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Channels []struct {
				Type string `xml:"type,attr"`
			} `xml:"channel"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Channels) == 0 {
		return false
	}
	known := map[string]bool{
		"pty": true, "unix": true, "spicevmc": true, "spiceport": true,
		"qemu-vdagent": true,
	}
	for _, channel := range parsed.Devices.Channels {
		if !known[strings.ToLower(strings.TrimSpace(channel.Type))] {
			return true
		}
	}
	return false
}
