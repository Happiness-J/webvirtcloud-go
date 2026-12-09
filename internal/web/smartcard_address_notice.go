package web

import (
	"encoding/xml"
	"strings"
)

// missingSmartcardAddress is a smartcard whose address does not name a bus
// slot. The card then has no recognizable address. The mode notice is
// separate and does not fill this one. The notice only names the card and
// never changes it.
type missingSmartcardAddress struct {
	Mode string
}

// smartcardsWithoutAddress lists smartcards that do not fill address type.
// A known mode does not count as an address. A definition that cannot be
// parsed, and a guest with no smartcard, are not marked. The result never
// changes the device.
func smartcardsWithoutAddress(domainXML string) []missingSmartcardAddress {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Smartcards []struct {
				Mode    string `xml:"mode,attr"`
				Address struct {
					Type string `xml:"type,attr"`
				} `xml:"address"`
			} `xml:"smartcard"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingSmartcardAddress
	for _, card := range domain.Devices.Smartcards {
		if strings.TrimSpace(card.Address.Type) != "" {
			continue
		}
		out = append(out, missingSmartcardAddress{Mode: strings.TrimSpace(card.Mode)})
	}
	return out
}
