package web

import (
	"encoding/xml"
	"strings"
)

// panicsWithoutAction reports that a readable definition has at least one
// panic device whose action is not destroy, restart, pause, or none. A
// crash then uses the default action. The panic model is a separate notice
// and is not consulted here. A guest with no panic device is not marked. A
// definition that cannot be parsed is not marked, so a lookup failure is
// not shown as a missing action. The result never changes the device.
func panicsWithoutAction(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Panics []struct {
				Action string `xml:"action,attr"`
			} `xml:"panic"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Panics) == 0 {
		return false
	}
	known := map[string]bool{"destroy": true, "restart": true, "pause": true, "none": true}
	for _, panicDev := range parsed.Devices.Panics {
		if !known[strings.ToLower(strings.TrimSpace(panicDev.Action))] {
			return true
		}
	}
	return false
}
