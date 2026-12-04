package web

import (
	"encoding/xml"
	"strings"
)

// redirdevsWithoutType reports that a readable definition has at least one
// USB redirection device whose type is not a known character-device source.
// The redirection then has no connection type. The USB controller model is a
// separate notice and is not consulted here. A guest with no redirection
// device is not marked. A definition that cannot be parsed is not marked, so
// a lookup failure is not shown as a missing type. The result never changes
// the device.
func redirdevsWithoutType(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Redirs []struct {
				Bus  string `xml:"bus,attr"`
				Type string `xml:"type,attr"`
			} `xml:"redirdev"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Redirs) == 0 {
		return false
	}
	known := map[string]bool{
		"dev": true, "file": true, "pipe": true, "unix": true, "tcp": true,
		"udp": true, "null": true, "stdio": true, "vc": true, "pty": true,
		"spicevmc": true, "spiceport": true, "nmdm": true, "qemu-vdagent": true,
		"dbus": true,
	}
	for _, redir := range parsed.Devices.Redirs {
		if !known[strings.ToLower(strings.TrimSpace(redir.Type))] {
			return true
		}
	}
	return false
}
