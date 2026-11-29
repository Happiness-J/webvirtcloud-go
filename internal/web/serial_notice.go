package web

import (
	"encoding/xml"
	"strings"
)

// virtioSerialNotice reports that a readable definition has no virtio-serial
// channel. The guest agent uses that channel, so a missing channel is a
// different reason from an agent that is not installed. The notice only
// compares the definition and never adds a channel.
type virtioSerialNotice struct{}

// missingVirtioSerial reports that a readable definition has no virtio-serial
// channel. A channel counts when its type is unix and its target type is
// virtio, or when its target name is the QEMU guest agent. An ISA serial port
// does not count. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as a missing channel. The result never adds a
// channel.
func missingVirtioSerial(xmlText string) *virtioSerialNotice {
	if strings.TrimSpace(xmlText) == "" {
		return nil
	}
	var parsed struct {
		Devices struct {
			Channels []struct {
				Type   string `xml:"type,attr"`
				Target struct {
					Type string `xml:"type,attr"`
					Name string `xml:"name,attr"`
				} `xml:"target"`
			} `xml:"channel"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return nil
	}
	for _, item := range parsed.Devices.Channels {
		kind := strings.ToLower(strings.TrimSpace(item.Type))
		target := strings.ToLower(strings.TrimSpace(item.Target.Type))
		name := strings.ToLower(strings.TrimSpace(item.Target.Name))
		if target == "virtio" || name == "org.qemu.guest_agent.0" || (kind == "unix" && target == "virtio") {
			return nil
		}
	}
	return &virtioSerialNotice{}
}
