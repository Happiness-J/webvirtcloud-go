package web

import (
	"encoding/xml"
	"strings"
)

// watchdogsWithoutModel reports that a readable definition has at least one
// watchdog whose model is not one of the known models. A timeout then uses
// the default device. The timeout action is a separate notice and is not
// consulted here. A guest with no watchdog is not marked. A definition that
// cannot be parsed is not marked, so a lookup failure is not shown as a
// missing model. The result never changes the watchdog.
func watchdogsWithoutModel(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Watchdogs []struct {
				Model string `xml:"model,attr"`
			} `xml:"watchdog"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Watchdogs) == 0 {
		return false
	}
	known := map[string]bool{
		"i6300esb": true,
		"ib700":    true,
		"diag288":  true,
		"itco":     true,
	}
	for _, watchdog := range parsed.Devices.Watchdogs {
		if !known[strings.ToLower(strings.TrimSpace(watchdog.Model))] {
			return true
		}
	}
	return false
}
