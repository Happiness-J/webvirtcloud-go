package web

import (
	"encoding/xml"
	"strings"
)

// serialsWithoutType reports that a readable definition has at least one
// serial device whose type is not a known character-device source. The
// serial port then uses the default source. The serial target type is a
// separate notice and is not consulted here. A guest with no serial device
// is not marked. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as a missing type. The result never changes
// the serial port.
func serialsWithoutType(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Serials []struct {
				Type string `xml:"type,attr"`
			} `xml:"serial"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Serials) == 0 {
		return false
	}
	known := map[string]bool{
		"dev": true, "file": true, "pipe": true, "unix": true, "tcp": true,
		"udp": true, "null": true, "stdio": true, "vc": true, "pty": true,
		"spicevmc": true, "spiceport": true, "nmdm": true, "qemu-vdagent": true,
		"dbus": true,
	}
	for _, serial := range parsed.Devices.Serials {
		if !known[strings.ToLower(strings.TrimSpace(serial.Type))] {
			return true
		}
	}
	return false
}
