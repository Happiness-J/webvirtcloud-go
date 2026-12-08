package web

import (
	"encoding/xml"
	"strings"
)

// missingPanicAddress is a panic device whose address does not name a bus
// slot. The crash notice then has no recognizable address. The model and
// action notices are separate and do not fill this one. The notice only
// names the device and never changes it.
type missingPanicAddress struct {
	Model string
}

// panicsWithoutAddress lists panic devices that do not fill address type.
// A known model or action does not count as an address. A definition that
// cannot be parsed, and a guest with no panic device, are not marked. The
// result never changes the device.
func panicsWithoutAddress(domainXML string) []missingPanicAddress {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Panics []struct {
				Model   string `xml:"model,attr"`
				Address struct {
					Type string `xml:"type,attr"`
				} `xml:"address"`
			} `xml:"panic"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingPanicAddress
	for _, panic := range domain.Devices.Panics {
		if strings.TrimSpace(panic.Address.Type) != "" {
			continue
		}
		out = append(out, missingPanicAddress{Model: strings.TrimSpace(panic.Model)})
	}
	return out
}
