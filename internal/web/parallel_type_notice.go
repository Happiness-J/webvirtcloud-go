package web

import (
	"encoding/xml"
	"strings"
)

// parallelsWithoutType reports that a readable definition has at least one
// parallel device whose type is not a known character-device source. The
// port then has no connection type. The serial target type is a separate
// notice and is not consulted here. A guest with no parallel device is not
// marked. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as a missing type. The result never changes the port.
func parallelsWithoutType(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Parallels []struct {
				Type string `xml:"type,attr"`
			} `xml:"parallel"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Parallels) == 0 {
		return false
	}
	known := map[string]bool{
		"dev": true, "file": true, "pipe": true, "unix": true, "tcp": true,
		"udp": true, "null": true, "stdio": true, "vc": true, "pty": true,
		"spicevmc": true, "spiceport": true, "nmdm": true, "qemu-vdagent": true,
		"dbus": true,
	}
	for _, parallel := range parsed.Devices.Parallels {
		if !known[strings.ToLower(strings.TrimSpace(parallel.Type))] {
			return true
		}
	}
	return false
}
