package web

import (
	"encoding/xml"
	"strings"
)

// missingHubAddress is a hub whose address does not name a type. The hub then
// has no recognizable address. The hub type notice is separate and does not
// fill this one. The notice only names the hub and never changes it.
type missingHubAddress struct {
	Type string
}

// hubsWithoutAddress lists hubs that do not fill address type. A known hub
// type does not count as an address. A definition that cannot be parsed, and
// a guest with no hub, are not marked. The result never changes the hub.
func hubsWithoutAddress(domainXML string) []missingHubAddress {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Hubs []struct {
				Type    string `xml:"type,attr"`
				Address struct {
					Type string `xml:"type,attr"`
				} `xml:"address"`
			} `xml:"hub"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingHubAddress
	for _, hub := range domain.Devices.Hubs {
		if strings.TrimSpace(hub.Address.Type) != "" {
			continue
		}
		out = append(out, missingHubAddress{Type: strings.TrimSpace(hub.Type)})
	}
	return out
}
