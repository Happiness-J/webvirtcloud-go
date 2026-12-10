package web

import (
	"encoding/xml"
	"strings"
)

// missingTPMProfileName is one emulator TPM whose profile name attribute is
// present but empty. The module then has no usable profile name. A module
// that omits name is not marked. name on another backend is not this notice.
// The TPM version notice is separate and is not consulted here. The notice
// only names the module and never changes it.
type missingTPMProfileName struct {
	Model string
}

// tpmsWithoutProfileName lists emulator TPMs that fill profile name with a
// blank value. A guest with no TPM, and a module that omits name, are not
// marked. name on another backend, or on a nested child, is not this name. A
// definition that cannot be parsed is not marked, so a lookup failure is not
// shown as an empty profile name. The result never changes a device.
func tpmsWithoutProfileName(domainXML string) []missingTPMProfileName {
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
						Name *string `xml:"name,attr"`
					} `xml:"profile"`
				} `xml:"backend"`
			} `xml:"tpm"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingTPMProfileName
	for _, tpm := range domain.Devices.TPMs {
		if strings.ToLower(strings.TrimSpace(tpm.Backend.Type)) != "emulator" {
			continue
		}
		if tpm.Backend.Profile.Name == nil || strings.TrimSpace(*tpm.Backend.Profile.Name) != "" {
			continue
		}
		out = append(out, missingTPMProfileName{Model: strings.TrimSpace(tpm.Model)})
	}
	return out
}
