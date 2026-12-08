package web

import (
	"encoding/xml"
	"strings"
)

// inputsWithoutType reports that a readable definition has at least one
// input device whose type is not one of the known types. The device then
// uses the default type. The input bus is a separate notice and is not
// consulted here. A guest with no input device is not marked. A definition
// that cannot be parsed is not marked, so a lookup failure is not shown as
// a missing type. The result never changes the device.
func inputsWithoutType(xmlText string) bool {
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
	known := map[string]bool{
		"tablet": true, "mouse": true, "keyboard": true,
		"passthrough": true, "evdev": true,
	}
	for _, input := range parsed.Devices.Inputs {
		if !known[strings.ToLower(strings.TrimSpace(input.Type))] {
			return true
		}
	}
	return false
}
