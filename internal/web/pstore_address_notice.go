package web

import (
	"encoding/xml"
	"strings"
)

// pstoresWithoutAddress reports that a readable definition has at least one
// pstore that does not fill address type. A known backend does not count as
// an address. A store that fills any address type, including an unknown type,
// is not marked. An address on a nested child, or on another device, is not
// this value. A definition that cannot be parsed, and a guest with no pstore,
// are not marked. The result never changes persistent storage.
func pstoresWithoutAddress(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	var domain struct {
		Devices struct {
			Pstores []struct {
				Address *struct {
					Type string `xml:"type,attr"`
				} `xml:"address"`
			} `xml:"pstore"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return false
	}
	for _, store := range domain.Devices.Pstores {
		if store.Address == nil || strings.TrimSpace(store.Address.Type) == "" {
			return true
		}
	}
	return false
}
