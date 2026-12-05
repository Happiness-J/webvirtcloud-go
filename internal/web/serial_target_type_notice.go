package web

import (
	"encoding/xml"
	"strings"
)

// serialsWithoutTargetType reports that a readable definition has at least
// one serial device whose target type is not one of the known types. The
// serial port then uses the default target. Whether a virtio serial channel
// exists is a separate notice and is not consulted here. A guest with no
// serial device is not marked. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as a missing type. The result
// never changes the serial port.
func serialsWithoutTargetType(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Serials []struct {
				Target struct {
					Type string `xml:"type,attr"`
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
	known := map[string]bool{
		"isa-serial": true, "usb-serial": true, "pci-serial": true,
		"spapr-vio-serial": true, "system-serial": true,
		"sclp-serial": true, "isa-debug": true,
	}
	for _, serial := range parsed.Devices.Serials {
		if !known[strings.ToLower(strings.TrimSpace(serial.Target.Type))] {
			return true
		}
	}
	return false
}
