package web

import (
	"encoding/xml"
	"strings"
)

// tpmsWithoutVersion reports that a readable definition has at least one
// TPM whose backend version is not 1.2 or 2.0. The module then has no
// version. The TPM model and backend type are separate notices and are not
// consulted here. A guest with no TPM is not marked. A definition that
// cannot be parsed is not marked, so a lookup failure is not shown as a
// missing version. The result never changes the device.
func tpmsWithoutVersion(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			TPMs []struct {
				Backend struct {
					Version string `xml:"version,attr"`
				} `xml:"backend"`
			} `xml:"tpm"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.TPMs) == 0 {
		return false
	}
	known := map[string]bool{"1.2": true, "2.0": true}
	for _, tpm := range parsed.Devices.TPMs {
		if !known[strings.TrimSpace(tpm.Backend.Version)] {
			return true
		}
	}
	return false
}
