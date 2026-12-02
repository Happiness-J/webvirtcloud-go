package web

import (
	"encoding/xml"
	"strings"
)

// missingKVMPvEOI reports that a readable definition does not turn the
// KVM pv-eoi feature on. Left unset, ending an interrupt still writes the
// APIC register. A missing features element, or a kvm pv-eoi feature that
// is absent, off, or not written as on, is marked. A definition that cannot
// be parsed is not marked, so a lookup failure is not shown as a disabled
// feature. The result never changes features and is independent of whether
// APIC EOI or KVM poll-control is on.
func missingKVMPvEOI(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			KVM *struct {
				PvEOI *struct {
					State string `xml:"state,attr"`
				} `xml:"pv-eoi"`
			} `xml:"kvm"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.KVM == nil || parsed.Features.KVM.PvEOI == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.KVM.PvEOI.State)) != "on"
}
