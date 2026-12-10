package web

import (
	"encoding/xml"
	"strings"
)

// hubsWithoutType reports that a readable definition has at least one hub
// whose type attribute is blank or not usb. The hub then has no usable type.
// The USB controller model notice is not consulted here. A guest with no hub
// is not marked. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an invalid hub type. The result never
// changes the hub.
func hubsWithoutType(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Hubs []struct {
				Type *string `xml:"type,attr"`
			} `xml:"hub"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, hub := range parsed.Devices.Hubs {
		value := ""
		if hub.Type != nil {
			value = *hub.Type
		}
		if !strings.EqualFold(strings.TrimSpace(value), "usb") {
			return true
		}
	}
	return false
}
