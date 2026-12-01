package web

import (
	"encoding/xml"
	"strings"
)

// missingIOAPICDriver reports that a readable definition does not set the
// ioapic driver to kvm. Left unset, the interrupt controller stays on the
// default driver. A missing features element, or an ioapic feature whose
// driver is absent or not written as kvm, is marked. A definition that cannot
// be parsed is not marked, so a lookup failure is not shown as a default
// driver. The result never changes features and is independent of whether
// APIC itself is on.
func missingIOAPICDriver(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			IOAPIC *struct {
				Driver string `xml:"driver,attr"`
			} `xml:"ioapic"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.IOAPIC == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.IOAPIC.Driver)) != "kvm"
}
