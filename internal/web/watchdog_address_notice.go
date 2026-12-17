package web

import (
	"encoding/xml"
	"strings"
)

// missingWatchdogAddress is a watchdog whose address does not name a type.
// The watchdog then has no recognizable address. The watchdog model notice is
// separate and does not fill this one. The notice only names the model and
// never changes the watchdog.
type missingWatchdogAddress struct {
	Model string
}

// watchdogsWithoutAddress lists watchdogs that do not fill address type. A
// known model does not count as an address. A definition that cannot be
// parsed, and a guest with no watchdog, are not marked. The result never
// changes the watchdog.
func watchdogsWithoutAddress(domainXML string) []missingWatchdogAddress {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Watchdogs []struct {
				Model   string `xml:"model,attr"`
				Address struct {
					Type string `xml:"type,attr"`
				} `xml:"address"`
			} `xml:"watchdog"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingWatchdogAddress
	for _, watchdog := range domain.Devices.Watchdogs {
		if strings.TrimSpace(watchdog.Address.Type) != "" {
			continue
		}
		out = append(out, missingWatchdogAddress{Model: strings.TrimSpace(watchdog.Model)})
	}
	return out
}
