package web

import (
	"encoding/xml"
	"strings"
)

// missingAPIC reports that a readable definition does not enable the APIC
// feature. Without it, a multiprocessor guest has an incomplete interrupt
// model. A missing features element, or an APIC feature that is absent or
// not on, is marked. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as a disabled feature. The result never
// changes features.
func missingAPIC(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			APIC *struct {
				State string `xml:"state,attr"`
			} `xml:"apic"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.APIC == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.APIC.State)) != "on"
}
