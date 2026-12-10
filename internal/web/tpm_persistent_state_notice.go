package web

import (
	"encoding/xml"
	"strings"
)

// missingTPMPersistentState is one emulator TPM whose persistent_state
// attribute is present but empty or not yes or no. The module then has no
// usable persistent state. A module that omits persistent_state is not
// marked. persistent_state on another backend is not this notice. The TPM
// version notice is separate and is not consulted here. The notice only
// names the module and never changes it.
type missingTPMPersistentState struct {
	Model string
}

// tpmsWithoutPersistentState lists emulator TPMs that fill persistent_state
// with a blank value or a value other than yes or no. A guest with no TPM,
// and a module that omits persistent_state, are not marked. persistent_state
// on another backend, or on a nested child, is not this state. A definition
// that cannot be parsed is not marked, so a lookup failure is not shown as
// an invalid persistent state. The result never changes a device.
func tpmsWithoutPersistentState(domainXML string) []missingTPMPersistentState {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			TPMs []struct {
				Model   string `xml:"model,attr"`
				Backend struct {
					Type            string  `xml:"type,attr"`
					PersistentState *string `xml:"persistent_state,attr"`
				} `xml:"backend"`
			} `xml:"tpm"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingTPMPersistentState
	for _, tpm := range domain.Devices.TPMs {
		if strings.ToLower(strings.TrimSpace(tpm.Backend.Type)) != "emulator" {
			continue
		}
		if tpm.Backend.PersistentState == nil || yesNoAttribute(tpm.Backend.PersistentState) {
			continue
		}
		out = append(out, missingTPMPersistentState{Model: strings.TrimSpace(tpm.Model)})
	}
	return out
}
