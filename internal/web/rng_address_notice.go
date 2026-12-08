package web

import (
	"encoding/xml"
	"strings"
)

// missingRNGAddress is an RNG device whose address does not name a bus slot.
// The device then has no recognizable address. The model, backend, and rate
// notices are separate and do not fill this one. The notice only names the
// device and never changes it.
type missingRNGAddress struct {
	Model string
}

// rngsWithoutAddress lists RNG devices that do not fill address type. A
// known model, backend, or rate does not count as an address. A definition
// that cannot be parsed, and a guest with no RNG device, are not marked.
// The result never changes the device.
func rngsWithoutAddress(domainXML string) []missingRNGAddress {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			RNGs []struct {
				Model   string `xml:"model,attr"`
				Address struct {
					Type string `xml:"type,attr"`
				} `xml:"address"`
			} `xml:"rng"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingRNGAddress
	for _, rng := range domain.Devices.RNGs {
		if strings.TrimSpace(rng.Address.Type) != "" {
			continue
		}
		out = append(out, missingRNGAddress{Model: strings.TrimSpace(rng.Model)})
	}
	return out
}
