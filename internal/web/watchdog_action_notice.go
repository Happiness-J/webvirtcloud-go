package web

import (
	"encoding/xml"
	"strings"
)

// watchdogsWithoutKnownAction reports that a readable definition has at
// least one watchdog whose action attribute is present but blank or not one
// of the known actions. The watchdog then has no usable action. Omitting
// action is not marked; that is the separate blank-action notice. The model
// and bus are not consulted here. A guest with no watchdog is not marked. A
// definition that cannot be parsed is not marked, so a lookup failure is
// not shown as an invalid action. The result never changes the watchdog.
func watchdogsWithoutKnownAction(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Watchdogs []struct {
				Action *string `xml:"action,attr"`
			} `xml:"watchdog"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{
		"reset": true, "shutdown": true, "poweroff": true, "pause": true,
		"dump": true, "none": true, "inject-nmi": true,
	}
	for _, watchdog := range parsed.Devices.Watchdogs {
		if watchdog.Action != nil && !known[strings.ToLower(strings.TrimSpace(*watchdog.Action))] {
			return true
		}
	}
	return false
}
