package web

import (
	"encoding/xml"
	"strings"
)

// missingCryptoAddress is a crypto device whose address does not name a bus
// slot. The device then has no recognizable address. The model notice is
// separate and does not fill this one. The notice only names the device and
// never changes it.
type missingCryptoAddress struct {
	Model string
}

// cryptosWithoutAddress lists crypto devices that do not fill address type.
// A known model does not count as an address. A definition that cannot be
// parsed, and a guest with no crypto device, are not marked. The result
// never changes the device.
func cryptosWithoutAddress(domainXML string) []missingCryptoAddress {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Cryptos []struct {
				Model   string `xml:"model,attr"`
				Address struct {
					Type string `xml:"type,attr"`
				} `xml:"address"`
			} `xml:"crypto"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingCryptoAddress
	for _, device := range domain.Devices.Cryptos {
		if strings.TrimSpace(device.Address.Type) != "" {
			continue
		}
		out = append(out, missingCryptoAddress{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
