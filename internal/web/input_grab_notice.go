package web

import (
	"encoding/xml"
	"strings"
)

// inputsWithoutGrab reports that a readable definition has at least one input
// device whose grab attribute is present but not all or mouse. The device
// then does not say how it is grabbed. A device without the attribute is not
// marked. The input type notice is separate and is not consulted here. A
// guest with no input device is not marked. A definition that cannot be
// parsed is not marked, so a lookup failure is not shown as a missing grab.
// The result never changes the device.
func inputsWithoutGrab(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Inputs []struct {
				Grab *string `xml:"grab,attr"`
			} `xml:"input"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{"all": true, "mouse": true}
	for _, input := range parsed.Devices.Inputs {
		if input.Grab == nil {
			continue
		}
		if !known[strings.ToLower(strings.TrimSpace(*input.Grab))] {
			return true
		}
	}
	return false
}
