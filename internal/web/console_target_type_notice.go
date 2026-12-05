package web

import (
	"encoding/xml"
	"strings"
)

// consolesWithoutTargetType reports that a readable definition has at least
// one text console whose target type is not one of the known types. The
// console then uses the default target. The graphics protocol is a separate
// notice and is not consulted here. A guest with no text console is not
// marked. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as a missing type. The result never changes the
// console.
func consolesWithoutTargetType(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Consoles []struct {
				Target struct {
					Type string `xml:"type,attr"`
				} `xml:"target"`
			} `xml:"console"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Consoles) == 0 {
		return false
	}
	known := map[string]bool{
		"xen": true, "serial": true, "virtio": true, "lxc": true,
		"openvz": true, "sclp": true, "sclplm": true,
	}
	for _, console := range parsed.Devices.Consoles {
		if !known[strings.ToLower(strings.TrimSpace(console.Target.Type))] {
			return true
		}
	}
	return false
}
