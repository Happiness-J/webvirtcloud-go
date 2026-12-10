package web

import (
	"encoding/xml"
	"strings"
)

// missingTPMProfileRemoveDisabled is one emulator TPM whose profile
// removeDisabled attribute is present but empty or not check or fips-host.
// The module then has no usable disabled-algorithm handling. A module that
// omits removeDisabled is not marked. removeDisabled on another backend is
// not this notice. The TPM version notice is separate and is not consulted
// here. The notice only names the module and never changes it.
type missingTPMProfileRemoveDisabled struct {
	Model string
}

// tpmsWithoutProfileRemoveDisabled lists emulator TPMs that fill profile
// removeDisabled with a blank value or a value other than check or
// fips-host. A guest with no TPM, and a module that omits removeDisabled,
// are not marked. removeDisabled on another backend, or on a nested child,
// is not this value. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an empty disabled-algorithm setting. The
// result never changes a device.
func tpmsWithoutProfileRemoveDisabled(domainXML string) []missingTPMProfileRemoveDisabled {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			TPMs []struct {
				Model   string `xml:"model,attr"`
				Backend struct {
					Type    string `xml:"type,attr"`
					Profile struct {
						RemoveDisabled *string `xml:"removeDisabled,attr"`
					} `xml:"profile"`
				} `xml:"backend"`
			} `xml:"tpm"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingTPMProfileRemoveDisabled
	for _, tpm := range domain.Devices.TPMs {
		if strings.ToLower(strings.TrimSpace(tpm.Backend.Type)) != "emulator" {
			continue
		}
		if tpm.Backend.Profile.RemoveDisabled == nil {
			continue
		}
		value := strings.ToLower(strings.TrimSpace(*tpm.Backend.Profile.RemoveDisabled))
		if value == "check" || value == "fips-host" {
			continue
		}
		out = append(out, missingTPMProfileRemoveDisabled{Model: strings.TrimSpace(tpm.Model)})
	}
	return out
}
