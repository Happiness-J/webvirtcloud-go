package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// serialsWithoutTargetPort reports that a readable definition has at least
// one serial device whose target port is present but not a whole number.
// The port then has no usable number. An omitted port is the implicit zero
// and is not marked. The serial type and target type are separate notices
// and are not consulted here. A guest with no serial device is not marked.
// A definition that cannot be parsed is not marked, so a lookup failure is
// not shown as a missing port. The result never changes the serial port.
func serialsWithoutTargetPort(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Serials []struct {
				Target struct {
					Port *string `xml:"port,attr"`
				} `xml:"target"`
			} `xml:"serial"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Serials) == 0 {
		return false
	}
	for _, serial := range parsed.Devices.Serials {
		if serial.Target.Port == nil {
			continue
		}
		value := strings.TrimSpace(*serial.Target.Port)
		if value == "" {
			return true
		}
		if _, err := strconv.ParseUint(value, 10, 32); err != nil {
			return true
		}
	}
	return false
}
