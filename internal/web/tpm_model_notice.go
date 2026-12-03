package web

import (
	"encoding/xml"
	"strings"
)

// tpmsWithoutModel reports that a readable definition has at least one TPM
// device whose model is not one of the known models. The device then uses
// the default model. The RNG backend is a separate notice and is not
// consulted here. A guest with no TPM is not marked. A definition that
// cannot be parsed is not marked, so a lookup failure is not shown as a
// missing model. The result never changes the device.
func tpmsWithoutModel(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			TPMs []struct {
				Model string `xml:"model,attr"`
			} `xml:"tpm"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.TPMs) == 0 {
		return false
	}
	known := map[string]bool{
		"tpm-tis":         true,
		"tpm-crb":         true,
		"tpm-spapr":       true,
		"spapr-tpm-proxy": true,
	}
	for _, tpm := range parsed.Devices.TPMs {
		if !known[strings.ToLower(strings.TrimSpace(tpm.Model))] {
			return true
		}
	}
	return false
}
