package web

import (
	"encoding/xml"
	"strings"
)

// watchdogsWithoutBus reports that a readable definition has at least one
// watchdog whose bus is not isa, pci, or usb. The watchdog then attaches on
// the default bus. The model and timeout action are separate notices and are
// not consulted here. A guest with no watchdog is not marked. A definition
// that cannot be parsed is not marked, so a lookup failure is not shown as
// a missing bus. The result never changes the watchdog.
func watchdogsWithoutBus(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Watchdogs []struct {
				Bus string `xml:"bus,attr"`
			} `xml:"watchdog"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Watchdogs) == 0 {
		return false
	}
	known := map[string]bool{"isa": true, "pci": true, "usb": true}
	for _, watchdog := range parsed.Devices.Watchdogs {
		if !known[strings.ToLower(strings.TrimSpace(watchdog.Bus))] {
			return true
		}
	}
	return false
}
