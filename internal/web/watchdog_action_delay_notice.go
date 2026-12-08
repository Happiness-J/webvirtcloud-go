package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// watchdogsWithoutActionDelay reports that a readable definition has at least
// one watchdog whose action delay is present but not a whole number. After a
// timeout the watchdog then uses the default delay. An omitted delay is not
// marked. The model, bus, and timeout action are separate notices and are
// not consulted here. A guest with no watchdog is not marked. A definition
// that cannot be parsed is not marked, so a lookup failure is not shown as
// a missing delay. The result never changes the watchdog.
func watchdogsWithoutActionDelay(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Watchdogs []struct {
				ActionDelay *string `xml:"actiondelay,attr"`
			} `xml:"watchdog"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Watchdogs) == 0 {
		return false
	}
	for _, watchdog := range parsed.Devices.Watchdogs {
		if watchdog.ActionDelay == nil {
			continue
		}
		value := strings.TrimSpace(*watchdog.ActionDelay)
		if value == "" {
			return true
		}
		if _, err := strconv.ParseUint(value, 10, 64); err != nil {
			return true
		}
	}
	return false
}
