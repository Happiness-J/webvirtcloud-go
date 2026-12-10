package web

import (
	"encoding/xml"
	"strings"
)

// missingTPMProfileSource is one emulator TPM whose profile source attribute
// is present but empty. The module then has no usable profile source. A
// module that omits source is not marked. source on another backend is not
// this notice. The TPM version notice is separate and is not consulted here.
// The notice only names the module and never changes it.
type missingTPMProfileSource struct {
	Model string
}

// tpmsWithoutProfileSource lists emulator TPMs that fill profile source with
// a blank value. A guest with no TPM, and a module that omits source, are not
// marked. source on another backend, or on a nested child, is not this
// source. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as an empty profile source. The result never changes a
// device.
func tpmsWithoutProfileSource(domainXML string) []missingTPMProfileSource {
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
						Source *string `xml:"source,attr"`
					} `xml:"profile"`
				} `xml:"backend"`
			} `xml:"tpm"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingTPMProfileSource
	for _, tpm := range domain.Devices.TPMs {
		if strings.ToLower(strings.TrimSpace(tpm.Backend.Type)) != "emulator" {
			continue
		}
		if tpm.Backend.Profile.Source == nil || strings.TrimSpace(*tpm.Backend.Profile.Source) != "" {
			continue
		}
		out = append(out, missingTPMProfileSource{Model: strings.TrimSpace(tpm.Model)})
	}
	return out
}
