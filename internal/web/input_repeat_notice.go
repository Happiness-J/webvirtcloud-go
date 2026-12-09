package web

import (
	"encoding/xml"
	"strings"
)

// inputsWithoutRepeat reports that a readable definition has at least one
// input device whose repeat attribute is present but not on or off. The
// device then does not say whether it repeats. A device without the
// attribute is not marked. The input bus notice is separate and is not
// consulted here. A guest with no input device is not marked. A definition
// that cannot be parsed is not marked, so a lookup failure is not shown as
// a missing repeat setting. The result never changes the device.
func inputsWithoutRepeat(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Inputs []struct {
				Repeat *string `xml:"repeat,attr"`
			} `xml:"input"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{"on": true, "off": true}
	for _, input := range parsed.Devices.Inputs {
		if input.Repeat == nil {
			continue
		}
		if !known[strings.ToLower(strings.TrimSpace(*input.Repeat))] {
			return true
		}
	}
	return false
}
