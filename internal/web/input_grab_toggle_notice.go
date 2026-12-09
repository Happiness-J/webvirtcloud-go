package web

import (
	"encoding/xml"
	"strings"
)

// inputsWithoutGrabToggle reports that a readable definition has at least
// one input device whose grabToggle attribute is present but blank or not
// one of the known shortcuts. The device then has no usable grab toggle.
// Omitting grabToggle is not marked; that is separate from the grab notice.
// The input type and grab value are not consulted here. A guest with no
// input device is not marked. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as an invalid shortcut. The
// result never changes the device.
func inputsWithoutGrabToggle(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Inputs []struct {
				GrabToggle *string `xml:"grabToggle,attr"`
			} `xml:"input"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{
		"ctrl-ctrl": true, "alt-alt": true, "shift-shift": true,
		"meta-meta": true, "scrolllock": true,
	}
	for _, input := range parsed.Devices.Inputs {
		if input.GrabToggle != nil && !known[strings.ToLower(strings.TrimSpace(*input.GrabToggle))] {
			return true
		}
	}
	return false
}
