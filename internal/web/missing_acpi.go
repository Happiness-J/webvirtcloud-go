package web

import (
	"encoding/xml"
	"strings"
)

// missingACPI reports that a readable definition does not enable the ACPI
// feature. The panel shutdown button and power events rely on that feature.
// A missing features element, or an ACPI feature that is absent or not on,
// is marked. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as a disabled feature. The result never changes features.
func missingACPI(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			ACPI *struct {
				State string `xml:"state,attr"`
			} `xml:"acpi"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.ACPI == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.ACPI.State)) != "on"
}
