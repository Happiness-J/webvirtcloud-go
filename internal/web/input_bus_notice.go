package web

import (
	"encoding/xml"
	"strings"
)

// inputsWithoutBus reports that a readable definition has at least one input
// device whose bus is not one of the known buses. The keyboard or pointer
// then uses the default bus. Whether a pointer tablet exists is a separate
// notice and is not consulted here. A guest with no input device is not
// marked. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as a missing bus. The result never changes the device.
func inputsWithoutBus(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Inputs []struct {
				Type string `xml:"type,attr"`
				Bus  string `xml:"bus,attr"`
			} `xml:"input"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Inputs) == 0 {
		return false
	}
	known := map[string]bool{"ps2": true, "usb": true, "xen": true, "virtio": true}
	for _, input := range parsed.Devices.Inputs {
		if !known[strings.ToLower(strings.TrimSpace(input.Bus))] {
			return true
		}
	}
	return false
}
