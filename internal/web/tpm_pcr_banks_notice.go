package web

import (
	"encoding/xml"
	"strings"
)

// missingTPMPCRBanks is one emulator TPM whose active_pcr_banks element is
// present but contains none of sha1, sha256, sha384, or sha512. The module
// then has no usable PCR bank. A module that omits active_pcr_banks is not
// marked. active_pcr_banks on another backend is not this notice. The TPM
// version notice is separate and is not consulted here. The notice only
// names the module and never changes it.
type missingTPMPCRBanks struct {
	Model string
}

var usableTPMPCRBanks = map[string]struct{}{
	"sha1":   {},
	"sha256": {},
	"sha384": {},
	"sha512": {},
}

// tpmsWithoutPCRBanks lists emulator TPMs that fill active_pcr_banks without
// a sha1, sha256, sha384, or sha512 child. A guest with no TPM, and a module
// that omits active_pcr_banks, are not marked. active_pcr_banks on another
// backend, or as an attribute, is not this element. A definition that cannot
// be parsed is not marked, so a lookup failure is not shown as an empty PCR
// bank. The result never changes a device.
func tpmsWithoutPCRBanks(domainXML string) []missingTPMPCRBanks {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			TPMs []struct {
				Model   string `xml:"model,attr"`
				Backend struct {
					Type           string `xml:"type,attr"`
					ActivePCRBanks *struct {
						Inner string `xml:",innerxml"`
					} `xml:"active_pcr_banks"`
				} `xml:"backend"`
			} `xml:"tpm"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingTPMPCRBanks
	for _, tpm := range domain.Devices.TPMs {
		if strings.ToLower(strings.TrimSpace(tpm.Backend.Type)) != "emulator" {
			continue
		}
		banks := tpm.Backend.ActivePCRBanks
		if banks == nil {
			continue
		}
		if tpmPCRBanksUsable(banks.Inner) {
			continue
		}
		out = append(out, missingTPMPCRBanks{Model: strings.TrimSpace(tpm.Model)})
	}
	return out
}

func tpmPCRBanksUsable(inner string) bool {
	decoder := xml.NewDecoder(strings.NewReader("<banks>" + inner + "</banks>"))
	for {
		token, err := decoder.Token()
		if err != nil {
			return false
		}
		start, ok := token.(xml.StartElement)
		if !ok || start.Name.Local == "banks" {
			continue
		}
		if _, ok := usableTPMPCRBanks[strings.ToLower(strings.TrimSpace(start.Name.Local))]; ok {
			return true
		}
	}
}
