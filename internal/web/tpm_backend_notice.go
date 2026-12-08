package web

import (
	"encoding/xml"
	"strings"
)

// tpmsWithoutBackend reports that a readable definition has at least one
// TPM whose backend type is not one of the known types. The module then
// uses the default backend. The TPM model is a separate notice and is not
// consulted here. A guest with no TPM is not marked. A definition that
// cannot be parsed is not marked, so a lookup failure is not shown as a
// missing backend. The result never changes the device.
func tpmsWithoutBackend(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			TPMs []struct {
				Backend struct {
					Type string `xml:"type,attr"`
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
	known := map[string]bool{
		"passthrough": true,
		"emulator":    true,
		"external":    true,
	}
	for _, tpm := range parsed.Devices.TPMs {
		if !known[strings.ToLower(strings.TrimSpace(tpm.Backend.Type))] {
			return true
		}
	}
	return false
}
