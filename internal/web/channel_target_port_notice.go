package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// channelsWithoutTargetPort reports that a readable definition has at least
// one channel with a target element whose port is present but blank or not a
// non-negative integer. The channel then has no usable target port. A channel
// without a target element is not marked. Omitting port is not marked. The
// target type is a separate notice and is not consulted here. A guest with no
// channel is not marked. A definition that cannot be parsed is not marked, so
// a lookup failure is not shown as a missing port. The result never changes
// the channel.
func channelsWithoutTargetPort(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Channels []struct {
				Target *struct {
					Port *string `xml:"port,attr"`
				} `xml:"target"`
			} `xml:"channel"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, channel := range parsed.Devices.Channels {
		if channel.Target == nil || channel.Target.Port == nil {
			continue
		}
		value := strings.TrimSpace(*channel.Target.Port)
		if value == "" {
			return true
		}
		if _, err := strconv.ParseUint(value, 10, 32); err != nil {
			return true
		}
	}
	return false
}
