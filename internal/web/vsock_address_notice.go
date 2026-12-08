package web

import (
	"encoding/xml"
	"strings"
)

// missingVsockAddress is a vsock device whose address does not name a bus
// slot. The socket then has no recognizable address. The identifier notice
// is separate and does not fill this one. The notice only names the device
// and never changes it.
type missingVsockAddress struct {
	Model string
}

// vsocksWithoutAddress lists vsock devices that do not fill address type.
// A known identifier does not count as an address. A definition that cannot
// be parsed, and a guest with no vsock, are not marked. The result never
// changes the device.
func vsocksWithoutAddress(domainXML string) []missingVsockAddress {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			VSocks []struct {
				Model   string `xml:"model,attr"`
				Address struct {
					Type string `xml:"type,attr"`
				} `xml:"address"`
			} `xml:"vsock"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingVsockAddress
	for _, vsock := range domain.Devices.VSocks {
		if strings.TrimSpace(vsock.Address.Type) != "" {
			continue
		}
		out = append(out, missingVsockAddress{Model: strings.TrimSpace(vsock.Model)})
	}
	return out
}
