package web

import (
	"encoding/xml"
	"strings"
)

// serialsWithoutSourceMode reports that a readable definition has at least
// one serial device with a source element whose mode is blank or not bind,
// connect, or server. The serial port then has no usable source mode. A
// serial device without a source element is not marked. The serial type is
// not consulted here. A guest with no serial device is not marked. A
// definition that cannot be parsed is not marked, so a lookup failure is
// not shown as an invalid mode. The result never changes the serial port.
func serialsWithoutSourceMode(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Serials []struct {
				Source *struct {
					Mode string `xml:"mode,attr"`
				} `xml:"source"`
			} `xml:"serial"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{"bind": true, "connect": true, "server": true}
	for _, serial := range parsed.Devices.Serials {
		if serial.Source != nil && !known[strings.ToLower(strings.TrimSpace(serial.Source.Mode))] {
			return true
		}
	}
	return false
}
