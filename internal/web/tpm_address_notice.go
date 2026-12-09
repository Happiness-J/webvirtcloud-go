package web

import (
	"encoding/xml"
	"strings"
)

// missingTPMAddress is a TPM whose address does not name a bus slot. The
// module then has no recognizable address. The model, backend, and version
// notices are separate and do not fill this one. The notice only names the
// module and never changes it.
type missingTPMAddress struct {
	Model string
}

// tpmsWithoutAddress lists TPM devices that do not fill address type. A
// known model, backend, or version does not count as an address. A
// definition that cannot be parsed, and a guest with no TPM, are not marked.
// The result never changes the module.
func tpmsWithoutAddress(domainXML string) []missingTPMAddress {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			TPMs []struct {
				Model   string `xml:"model,attr"`
				Address struct {
					Type string `xml:"type,attr"`
				} `xml:"address"`
			} `xml:"tpm"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingTPMAddress
	for _, tpm := range domain.Devices.TPMs {
		if strings.TrimSpace(tpm.Address.Type) != "" {
			continue
		}
		out = append(out, missingTPMAddress{Model: strings.TrimSpace(tpm.Model)})
	}
	return out
}
